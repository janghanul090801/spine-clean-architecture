package interceptor

import (
	"github.com/NARUBROWN/spine/core"
	spinectx "github.com/NARUBROWN/spine/pkg/spine"
)

type SecurityHeadersInterceptor struct{}

func NewSecurityHeadersInterceptor() *SecurityHeadersInterceptor {
	return &SecurityHeadersInterceptor{}
}

func (*SecurityHeadersInterceptor) PreHandle(ctx spinectx.Ctx, _ core.HandlerMeta) error {
	response, ok := ctx.HTTPResponseContext()
	if !ok {
		return nil
	}

	response.SetHeader("X-Content-Type-Options", "nosniff")
	response.SetHeader("X-Frame-Options", "DENY")
	response.SetHeader("X-XSS-Protection", "1; mode=block")
	response.SetHeader("Referrer-Policy", "strict-origin-when-cross-origin")
	response.SetHeader("Content-Security-Policy", "default-src 'self'")
	response.SetHeader("Permissions-Policy", "geolocation=(), microphone=(), camera=()")

	if request, ok := ctx.HTTPRequestContext(); ok && request.Header("X-Forwarded-Proto") == "https" {
		response.SetHeader("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
	}

	return nil
}

func (*SecurityHeadersInterceptor) PostHandle(spinectx.Ctx, core.HandlerMeta) {}

func (*SecurityHeadersInterceptor) BeforeResponse(spinectx.Ctx, core.HandlerMeta, error) error {
	return nil
}

func (*SecurityHeadersInterceptor) AfterCompletion(spinectx.Ctx, core.HandlerMeta, error) {}
