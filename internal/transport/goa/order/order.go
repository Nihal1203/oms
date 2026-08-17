package order

import (
	"context"

	goaorder "github.com/Nihal1203/oms/gen/order"
	"github.com/Nihal1203/oms/internal/order"
)

type Service struct {
	orders order.Service
}

func New(service order.Service) goaorder.Service {
	return &Service{orders: service}
}

func (s *Service) PlaceOrder(ctx context.Context, payload *goaorder.CreateOrderPayload) (string, error) {
	orders := make(map[int32]order.OrderData, len(payload.Items))
	for id, item := range payload.Items {
		orders[id] = order.OrderData{Quantity: item.Quantity, Size: item.Size}
	}
	return s.orders.PlaceOrder(ctx, orders)
}

var _ goaorder.Service = (*Service)(nil)
