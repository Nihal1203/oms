package order

import "context"

type Service interface {
	PlaceOrder(ctx context.Context, orders map[int32]OrderData) (string, error)
}

type SqlcRepsitory interface {
	CreateOrder(ctx context.Context, newOrder NewOrder) error
	GetItemByID(ctx context.Context, id int64) (Item, error)
}

type OrderData struct {
	Quantity int64
	Size     string
}

type Item struct {
	Name  string
	Price int64
}
