package design

import (
	. "goa.design/goa/v3/dsl"
)

var SessionAuth = APIKeySecurity("session", func() {
	Description("Opaque session token passed as a Bearer token and validated in Redis")
})

var _ = Service("order", func() {

	Description("This is an order service")

	Method("placeOrder", func() {
		// Security(SessionAuth)

		Payload(CreateOrderPayload)
		Result(String)

		HTTP(func() {
			POST("v1/order/placeorder")

		})
	})

})

var OrderData = Type("OrderData", func() {
	Description("This is an order create payload")
	Field(1, "quantity", Int64, func() {
		Minimum(1)
	})
	Field(2, "size", String, func() {
		Enum("S", "M", "L")
	})
	Required("quantity", "size")
})

var CreateOrderPayload = Type("CreateOrderPayload", func() {
	Attribute("items", MapOf(Int32, OrderData, func() {
		MinLength(1)
	}))
	Required("items")
})
