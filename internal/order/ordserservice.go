package order

import (
	"context"
	"encoding/json"
	"errors"
	"math"

	"github.com/Nihal1203/oms/internal/authenticate"
	"github.com/jackc/pgx/v5"
)

type OrderService struct {
	s SqlcRepsitory
}

func NewOrderService(sqlservice SqlcRepsitory) Service {
	return &OrderService{s: sqlservice}
}

func (o *OrderService) PlaceOrder(ctx context.Context, orders map[int32]OrderData) (string, error) {
	session, ok := authenticate.SessionFromContext(ctx)
	if !ok || session.UserID <= 0 || session.Email == "" {
		return "", authenticate.ErrUnauthenticated
	}
	if len(orders) == 0 {
		return "", errors.New("at least one item is required")
	}

	var amount int64
	for itemID, data := range orders {
		item, err := o.s.GetItemByID(ctx, int64(itemID))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return "", errors.New("item not found")
			}
			return "", errors.New("error while fetching item")
		}
		if data.Quantity > 0 && item.Price > math.MaxInt64/data.Quantity {
			return "", errors.New("order amount is too large")
		}
		lineAmount := item.Price * data.Quantity
		if amount > math.MaxInt64-lineAmount {
			return "", errors.New("order amount is too large")
		}
		amount += lineAmount
	}

	orderDetails, err := json.Marshal(orders)
	if err != nil {
		return "", errors.New("error while encoding order details")
	}

	err = o.s.CreateOrder(ctx, NewOrder{
		Userid:       session.UserID,
		OrderDetails: orderDetails,
		Status:       "PAYMENTPENDING",
		Amount:       amount,
	})
	if err != nil {
		return "", errors.New("error while creating order")
	}

	return "link", nil
}

var _ Service = (*OrderService)(nil)
