package domain

type Order struct{ ID int }

type OrderID int

type OrderStore interface{ Get(OrderID) Order }

type OrderAlias = Order

type Box[T any] struct{ V T }
