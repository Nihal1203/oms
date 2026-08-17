package order

import (
	"context"

	ordersqlc "github.com/Nihal1203/oms/internal/order/sqlc"
)

type OrderSqlcService struct {
	*ordersqlc.Queries
}

func NewOrderSqlcService(queries *ordersqlc.Queries) SqlcRepsitory {
	return &OrderSqlcService{queries}
}

func (os *OrderSqlcService) CreateOrder(ctx context.Context, newOrder NewOrder) error {

	order := ordersqlc.CreateOrderParams{
		Userid:       newOrder.Userid,
		Orderdetails: newOrder.OrderDetails,
		Status:       newOrder.Status,
		Amount:       newOrder.Amount,
	}

	return os.Queries.CreateOrder(ctx, order)
}

func (os *OrderSqlcService) GetItemByID(ctx context.Context, id int64) (Item, error) {
	item, err := os.Queries.GetItemById(ctx, id)
	if err != nil {
		return Item{}, err
	}
	return Item{Name: item.Name, Price: item.Price}, nil
}
