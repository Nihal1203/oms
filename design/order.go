package design

import (
	. "goa.design/goa/v3/dsl"
)

var SessionAuth = JWTSecurity("session", func() {
	Description("Session ID passed as Bearer token")
})

var _ = Service("order", func() {

	Description("This is an order service")

	Method("placeOrder", func() {
		Security(SessionAuth)

		Payload(CreateOrderPayload)
		Result(String)

		HTTP(func() {
			POST("v1/order/placeorder")

		})
	})

})

var OrderData = Type("OrderData", func() {
	Description("This is an order create payload")
	Field(1, "quantity", Int64)
	Field(2, "size", String, func() {
		Enum("S", "M", "L")
	})
	Required("quantity", "size")
})

var CreateOrderPayload = MapOf(Int32, OrderData)
