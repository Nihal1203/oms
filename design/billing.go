package design

import (
	. "goa.design/goa/v3/dsl"
)

var _ = Service("billing", func() {
	Description("This is a billing service which will talk to order service via grpc call")

	Method("CreatePaymentLink", func() {

	})
})
