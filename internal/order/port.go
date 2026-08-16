package order

import "context"

type Service interface {
	PlaceOrder(ctx context.Context, orders map[int32]OrderData) (string, error)
}

type SqlcRepsitory interface {
}

type OrderData struct {
	Quantity int64
	Size     string
}
