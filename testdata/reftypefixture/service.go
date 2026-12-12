package reftypefixture

import (
	"time"

	"example.com/reftypefixture/domain"
)

type OrderService struct {
	*domain.Box[domain.OrderID]

	Store    domain.OrderStore
	Ptr      **domain.Order
	ByID     map[domain.OrderID]domain.Order
	Events   chan domain.Order
	List     []domain.Order
	Fixed    [3]domain.Order
	Callback func(domain.OrderID) (domain.Order, error)
	Alias    domain.OrderAlias
	Boxed    domain.Box[domain.Order]
	Anon     struct{ Store domain.OrderStore }
	Iface    interface{ Find() domain.OrderID }
	Timeout  time.Duration
	Name     string
	Later    Later
}

type Later struct{}

type Generic[T any] struct{ V T }
