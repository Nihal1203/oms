package order

import "context"

type OrderService struct {
}

func NewOrderService() Service {
	return &OrderService{}
}

func (o *OrderService) PlaceOrder(ctx context.Context, orders map[int32]OrderData) (string, error) {
	return "order placed", nil
}

var _ Service = (*OrderService)(nil)
