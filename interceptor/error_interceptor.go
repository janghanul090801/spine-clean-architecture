package interceptor

import (
	"database/sql"
	"errors"

	validation "github.com/NARUBROWN/spine/contract/validator"
	"github.com/NARUBROWN/spine/core"
	"github.com/NARUBROWN/spine/pkg/httperr"
	spinectx "github.com/NARUBROWN/spine/pkg/spine"
	"github.com/janghanul090801/spine-clean-architecture/internal/logger"
	"go.uber.org/zap"
)

type ErrorInterceptor struct {
	logger *zap.Logger
}

func NewErrorInterceptor() *ErrorInterceptor {
	return &ErrorInterceptor{
		logger: logger.GetLogger(),
	}
}

func (*ErrorInterceptor) PreHandle(spinectx.Ctx, core.HandlerMeta) error {
	return nil
}

func (*ErrorInterceptor) PostHandle(spinectx.Ctx, core.HandlerMeta) {}

func (*ErrorInterceptor) BeforeResponse(spinectx.Ctx, core.HandlerMeta, error) error {
	return nil
}

func (i *ErrorInterceptor) AfterCompletion(ctx spinectx.Ctx, meta core.HandlerMeta, err error) {
	if err == nil {
		return
	}

	if _, ok := errors.AsType[*httperr.HTTPError](err); ok {
		return
	}

	if errors.Is(err, sql.ErrNoRows) {
		return
	}

	if _, ok := validation.AsError(err); ok {
		return
	}

	fields := []zap.Field{zap.Error(err)}
	if request, ok := ctx.HTTPRequestContext(); ok {
		fields = append(fields,
			zap.String("method", request.Method()),
			zap.String("path", request.Path()),
		)
	}
	if meta.ControllerType != nil {
		fields = append(fields, zap.String("controller", meta.ControllerType.Name()))
	}
	fields = append(fields, zap.String("handler", meta.MethodName))

	i.logger.Error("Unexpected error", fields...)
}
