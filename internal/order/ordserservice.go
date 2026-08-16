package order

type OrderService struct {
}

func NewOrderService() Service {
	return &OrderService{}
}
