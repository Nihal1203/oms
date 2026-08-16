package design

import (
	. "goa.design/goa/v3/dsl"
)

var _ = Service("user", func() {
	Description("This is a user service.This server contains all user related functionalities.")

	Method("signup", func() {
		Payload(UserRegisterPayload)
		Result(UserRegisterResponse)

		HTTP(func() {
			POST("v1/users/register")
		})
	})

	Method("login", func() {
		Payload(UserLoginPayload)
		Result(UserLoginResponse)
		HTTP(func() {
			POST("v1/users/login")
		})
	})

	Method("editProfile", func() {
		Payload(UserProfilePayload)
		Result(UserProfileResponse)
		HTTP(func() {
			POST("v1/users/editprofile")
		})
	})
})

var UserRegisterPayload = Type("UserRegisterPayload", func() {
	Description("This is a user creation payload")
	Attribute("firstName", String)
	Attribute("lastName", String)
	Attribute("email", func() {
		Format(FormatEmail)
	})
	Attribute("password", String)
	Required("firstName", "email", "password")
})

var UserRegisterResponse = Type("UserRegisterResponse", func() {
	Attribute("email", func() {
		Format(FormatEmail)
	})
	Attribute("status", String)
})

var UserLoginPayload = Type("UserLoginPayload", func() {
	Attribute("email", func() {
		Format(FormatEmail)
	})
	Attribute("password", String)
	Required("email", "password")
})

var UserLoginResponse = Type("UserLoginResponse", func() {
	Attribute("session", String)
})

var UserProfilePayload = Type("UserProfilePayload", func() {
	Field(1, "line1", String, func() {
		MaxLength(250)
	})
	Field(2, "line2", String, func() {
		MaxLength(250)
	})
	Field(3, "city", String, func() {
		MaxLength(50)
	})
	Field(4, "state", String, func() {
		MaxLength(50)
	})
	Field(5, "zipcode", String, func() {
		MaxLength(50)
	})

	Required("line1","city","state","zipcode")
})

var UserProfileResponse = Type("UserProfileResponse", func() {
	Attribute("status", String, func() {
		Enum("SUCCESS", "FAIL")
	})
	Attribute("message", String)

	Required("status")
})
