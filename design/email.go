package design

import (
	. "goa.design/goa/v3/dsl"
)

var _ = Service("email", func() {
	Description("Email template management service")

	Method("create", func() {
		Payload(CreateEmailTemplatePayload)
		Result(EmailTemplate)
		HTTP(func() {
			POST("v1/email-templates")
			Response(StatusCreated)
		})
	})

	Method("get", func() {
		Payload(EmailTemplateKeyPayload)
		Result(EmailTemplate)
		Error("not_found", ErrorResult)
		HTTP(func() {
			GET("v1/email-templates/{templateKey}")
			Param("templateKey")
			Response(StatusOK)
			Response("not_found", StatusNotFound)
		})
	})

	Method("update", func() {
		Payload(UpdateEmailTemplatePayload)
		Result(EmailTemplate)
		Error("not_found", ErrorResult)
		HTTP(func() {
			PUT("v1/email-templates/{templateKey}")
			Param("templateKey")
			Response(StatusOK)
			Response("not_found", StatusNotFound)
		})
	})

	Method("delete", func() {
		Payload(EmailTemplateKeyPayload)
		Error("not_found", ErrorResult)
		HTTP(func() {
			DELETE("v1/email-templates/{templateKey}")
			Param("templateKey")
			Response(StatusNoContent)
			Response("not_found", StatusNotFound)
		})
	})

	Method("publish", func() {
		Payload(PublishEmailTemplatePayload)
		Result(EmailTemplate)
		Error("not_found", ErrorResult)
		HTTP(func() {
			POST("v1/email-templates/{templateKey}/publish/{version}")
			Param("templateKey")
			Param("version")
			Response(StatusOK)
			Response("not_found", StatusNotFound)
		})
	})

	Method("preview", func() {
		Payload(PreviewEmailTemplatePayload)
		Result(EmailPreview)
		Error("not_found", ErrorResult)
		HTTP(func() {
			POST("v1/email-templates/{templateKey}/preview")
			Param("templateKey")
			Response(StatusOK)
			Response("not_found", StatusNotFound)
		})
	})
})

var CreateEmailTemplatePayload = Type("CreateEmailTemplatePayload", func() {
	Attribute("templateKey", String, func() {
		Pattern(`^[a-z0-9]+(?:[_-][a-z0-9]+)*$`)
		MaxLength(150)
	})
	Attribute("subject", String, func() { MinLength(1) })
	Attribute("bodyHtml", String, func() { MinLength(1) })
	Attribute("bodyText", String)
	Attribute("variables", ArrayOf(String))
	Required("templateKey", "subject", "bodyHtml")
})

var UpdateEmailTemplatePayload = Type("UpdateEmailTemplatePayload", func() {
	Attribute("templateKey", String, func() {
		Pattern(`^[a-z0-9]+(?:[_-][a-z0-9]+)*$`)
		MaxLength(150)
	})
	Attribute("subject", String, func() { MinLength(1) })
	Attribute("bodyHtml", String, func() { MinLength(1) })
	Attribute("bodyText", String)
	Attribute("variables", ArrayOf(String))
	Required("templateKey", "subject", "bodyHtml")
})

var EmailTemplateKeyPayload = Type("EmailTemplateKeyPayload", func() {
	Attribute("templateKey", String, func() {
		Pattern(`^[a-z0-9]+(?:[_-][a-z0-9]+)*$`)
		MaxLength(150)
	})
	Required("templateKey")
})

var PublishEmailTemplatePayload = Type("PublishEmailTemplatePayload", func() {
	Attribute("templateKey", String, func() {
		Pattern(`^[a-z0-9]+(?:[_-][a-z0-9]+)*$`)
		MaxLength(150)
	})
	Attribute("version", Int32, func() { Minimum(1) })
	Required("templateKey", "version")
})

var PreviewEmailTemplatePayload = Type("PreviewEmailTemplatePayload", func() {
	Attribute("templateKey", String, func() {
		Pattern(`^[a-z0-9]+(?:[_-][a-z0-9]+)*$`)
		MaxLength(150)
	})
	Attribute("variables", MapOf(String, String))
	Required("templateKey")
})

var EmailTemplate = ResultType("EmailTemplate", func() {
	Attribute("id", Int64)
	Attribute("templateKey", String)
	Attribute("version", Int32)
	Attribute("subject", String)
	Attribute("bodyHtml", String)
	Attribute("bodyText", String)
	Attribute("variables", ArrayOf(String))
	Attribute("status", String)
	Attribute("createdAt", String)
	Attribute("updatedAt", String)
	Required("id", "templateKey", "version", "subject", "bodyHtml", "status", "createdAt", "updatedAt")
})

var EmailPreview = ResultType("EmailPreview", func() {
	Attribute("subject", String)
	Attribute("bodyHtml", String)
	Attribute("bodyText", String)
	Required("subject", "bodyHtml")
})
