package types_test

import (
	"testing"

	"github.com/saintedlama/archscout"
	"github.com/saintedlama/archscout/internaltest"
	"github.com/saintedlama/archscout/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func findType(t *testing.T, ws *archscout.Workspace, name string) types.Item {
	t.Helper()
	for _, ti := range ws.Types.All() {
		if ti.Name == name {
			return ti
		}
	}
	t.Fatalf("type %q not found", name)
	return types.Item{}
}

func TestTypeFields_StructFieldsAndEmbeds(t *testing.T) {
	ws := internaltest.LoadFixtureWorkspace(t, "typestructfixture", archscout.WithTypeInfo())
	user := findType(t, ws, "User")

	require.Len(t, user.Fields, 9,
		"embed + Name + Email + Age + Year + Roles + Sessions + Notify + Hook")

	// Embedded field appears first in source order with Embedded == true.
	embed := user.Fields[0]
	assert.True(t, embed.Embedded, "first field should be the embedded inner.Base")
	assert.Empty(t, embed.Name)
	assert.Equal(t, "inner.Base", embed.TypeName, "syntactic source text preserved")
	assert.Equal(t,
		"example.com/typestructfixture/inner.Base",
		embed.TypeQName,
		"WithTypeInfo resolves cross-package embed qname",
	)

	// Tagged fields preserve their tag contents (without backticks).
	name := user.Fields[1]
	assert.Equal(t, "Name", name.Name)
	assert.Equal(t, "string", name.TypeName)
	assert.Equal(t, `json:"name"`, name.Tag)

	email := user.Fields[2]
	assert.Equal(t, "Email", email.Name)
	assert.Equal(t, `json:"email,omitempty"`, email.Tag)

	age := user.Fields[3]
	year := user.Fields[4]
	assert.Equal(t, "Age", age.Name)
	assert.Equal(t, "Year", year.Name)
	assert.Equal(t, "int", age.TypeName)
	assert.Equal(t, "int", year.TypeName)

	// Composite types render via go/printer rather than the empty-string
	// fallback that exprText produced before typeText was added.
	roles := user.Fields[5]
	assert.Equal(t, "Roles", roles.Name)
	assert.Equal(t, "[]string", roles.TypeName)
	assert.Empty(t, roles.TypeQName, "composite types have no Named qname")

	sessions := user.Fields[6]
	assert.Equal(t, "Sessions", sessions.Name)
	assert.Equal(t, "map[inner.SessionID]*inner.Base", sessions.TypeName)
	assert.Empty(t, sessions.TypeQName)

	notify := user.Fields[7]
	assert.Equal(t, "Notify", notify.Name)
	assert.Equal(t, "chan inner.Event", notify.TypeName)

	hook := user.Fields[8]
	assert.Equal(t, "Hook", hook.Name)
	assert.Equal(t, "func(in string) (string, error)", hook.TypeName)

	assert.Equal(t,
		[]string{"example.com/typestructfixture/inner.Base"},
		user.Embeds,
		"Embeds prefers qname over syntactic text when type info is present",
	)
}

func TestTypeMethods_InterfaceMethodsAndEmbeds(t *testing.T) {
	ws := internaltest.LoadFixtureWorkspace(t, "typestructfixture", archscout.WithTypeInfo())
	svc := findType(t, ws, "Service")

	// Methods lists only directly declared methods.
	require.Len(t, svc.Methods, 2)
	assert.Equal(t, "Run", svc.Methods[0].Name)
	assert.Equal(t, "Stop", svc.Methods[1].Name)

	// QName composition uses the package ID of the declaring file.
	assert.Equal(t,
		"example.com/typestructfixture.Service.Run",
		svc.Methods[0].QName,
	)
	assert.Equal(t,
		"example.com/typestructfixture.Service.Stop",
		svc.Methods[1].QName,
	)

	assert.Contains(t, svc.Embeds, "io.Reader")
	assert.Contains(t, svc.Embeds, "example.com/typestructfixture/inner.Pinger")
}

func TestTypeStructure_WithoutTypeInfoLeavesQNamesEmpty(t *testing.T) {
	ws := internaltest.LoadFixtureWorkspace(t, "typestructfixture")

	user := findType(t, ws, "User")
	require.Len(t, user.Fields, 9)

	for _, f := range user.Fields {
		assert.Empty(t, f.TypeQName,
			"TypeQName should be empty without WithTypeInfo: %s", f.Name)
	}

	// typeText still renders composite types correctly without type info —
	// it only relies on the FileSet, which is always present.
	sessions := user.Fields[6]
	assert.Equal(t, "map[inner.SessionID]*inner.Base", sessions.TypeName)

	// Embeds falls back to syntactic source text in the absence of type info.
	assert.Equal(t, []string{"inner.Base"}, user.Embeds)

	svc := findType(t, ws, "Service")
	for _, m := range svc.Methods {
		assert.Empty(t, m.QName,
			"interface method QName is composed from package ID even without type info")
	}
}

func TestTypeFields_FieldRefsPointAtFields(t *testing.T) {
	ws := internaltest.LoadFixtureWorkspace(t, "typestructfixture", archscout.WithTypeInfo())
	user := findType(t, ws, "User")

	byName := map[string]types.FieldInfo{}
	for _, f := range user.Fields {
		byName[f.Name] = f
	}

	tests := []struct {
		field     string
		line, col int
		match     string
	}{
		{field: "", line: 10, col: 2, match: "embedded inner.Base"}, // embedded: points at the type
		{field: "Name", line: 12, col: 2, match: "field Name string"},
		{field: "Age", line: 14, col: 2, match: "field Age int"},
		{field: "Year", line: 14, col: 7, match: "field Year int"}, // second name on the same line
	}
	for _, tt := range tests {
		ref := byName[tt.field].Ref
		assert.Equal(t, tt.line, ref.Line, "line of field %q", tt.field)
		assert.Equal(t, tt.col, ref.Column, "column of field %q", tt.field)
		assert.Equal(t, archscout.RefKindField, ref.Kind, "kind of field %q", tt.field)
		assert.Equal(t, tt.match, ref.Match, "match of field %q", tt.field)
		assert.Contains(t, ref.Filename, "typestructfixture/types.go")
	}
}

func TestTypeFields_EmbedRefsParallelToEmbeds(t *testing.T) {
	ws := internaltest.LoadFixtureWorkspace(t, "typestructfixture", archscout.WithTypeInfo())

	user := findType(t, ws, "User")
	require.Len(t, user.EmbedRefs, len(user.Embeds))
	assert.Equal(t, 10, user.EmbedRefs[0].Line)
	assert.Equal(t, 2, user.EmbedRefs[0].Column)

	svc := findType(t, ws, "Service")
	require.Equal(t, []string{"io.Reader", "example.com/typestructfixture/inner.Pinger"}, svc.Embeds)
	require.Len(t, svc.EmbedRefs, 2)
	assert.Equal(t, 26, svc.EmbedRefs[0].Line, "io.Reader")
	assert.Equal(t, 27, svc.EmbedRefs[1].Line, "inner.Pinger")
	for _, ref := range svc.EmbedRefs {
		assert.Equal(t, 2, ref.Column)
		assert.Equal(t, archscout.RefKindField, ref.Kind)
	}
}

func TestTypeFields_EmbedRefsWithoutTypeInfo(t *testing.T) {
	ws := internaltest.LoadFixtureWorkspace(t, "typestructfixture")

	for _, name := range []string{"User", "Service"} {
		ti := findType(t, ws, name)
		require.NotEmpty(t, ti.Embeds, name)
		require.Len(t, ti.EmbedRefs, len(ti.Embeds), "%s: EmbedRefs must stay parallel to syntactic Embeds", name)
		for i, ref := range ti.EmbedRefs {
			assert.Equal(t, archscout.RefKindField, ref.Kind, "%s embed %d", name, i)
			assert.Equal(t, 2, ref.Column, "%s embed %d", name, i)
			assert.Greater(t, ref.Line, ti.Ref.Line, "%s embed %d should be below the declaration", name, i)
		}
	}
}
