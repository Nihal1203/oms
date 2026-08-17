package order

type NewOrder struct {
	Userid       int64  `json:"userid"`
	OrderDetails []byte `json:"orderdetails"`
	Status       string `json:"status"`
	Amount       int64  `json:"amount"`
}
