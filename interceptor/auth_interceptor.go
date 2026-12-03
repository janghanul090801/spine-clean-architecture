package interceptor

import (
	"strings"

	"github.com/NARUBROWN/spine/core"
	"github.com/NARUBROWN/spine/pkg/httperr"
	"github.com/NARUBROWN/spine/pkg/spine"
	"github.com/janghanul090801/spine-clean-architecture/config"
	"github.com/janghanul090801/spine-clean-architecture/internal/token"
	"go.uber.org/zap"
)

type AuthInterceptor struct {
	logger *zap.Logger
}

func NewAuthInterceptor(logger *zap.Logger) *AuthInterceptor {
	return &AuthInterceptor{
		logger: logger,
	}
}

func (*AuthInterceptor) Constructor(logger *zap.Logger) *AuthInterceptor {
	return NewAuthInterceptor(logger)
}

func (i *AuthInterceptor) PreHandle(ctx spine.Ctx, _ core.HandlerMeta) error {
	request, ok := ctx.HTTPRequestContext()
	if !ok {
		return httperr.InternalServerError("HTTP request context unavailable")
	}

	authHeader := request.Header("Authorization")
	if authHeader == "" {
		return httperr.Unauthorized("Authorization header is empty")
	}

	t := strings.SplitN(authHeader, " ", 2)
	if len(t) != 2 || !strings.EqualFold(t[0], "Bearer") {
		return httperr.Unauthorized("Not authorized")
	}

	authToken := t[1]
	authorized, err := token.IsAuthorized(authToken, config.E.AccessTokenSecret)
	if err != nil {
		return httperr.Unauthorized(err.Error())
	}
	if !authorized {
		return httperr.Unauthorized("Not authorized")
	}

	userID, err := token.ExtractIDFromToken(authToken, config.E.AccessTokenSecret)
	if err != nil {
		return httperr.Unauthorized(err.Error())
	}

	ctx.ExecutionContext().Set("id", userID)
	return nil
}

func (*AuthInterceptor) PostHandle(spine.Ctx, core.HandlerMeta) {}

func (*AuthInterceptor) BeforeResponse(spine.Ctx, core.HandlerMeta, error) error {
	return nil
}

func (*AuthInterceptor) AfterCompletion(spine.Ctx, core.HandlerMeta, error) {}
