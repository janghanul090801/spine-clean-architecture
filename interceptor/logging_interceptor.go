package interceptor

import (
	"time"

	"github.com/NARUBROWN/spine/core"
	spinectx "github.com/NARUBROWN/spine/pkg/spine"
	"github.com/janghanul090801/spine-clean-architecture/internal/logger"
	"go.uber.org/zap"
)

type LoggingInterceptor struct {
	logger *zap.Logger
}

func NewLoggingInterceptor() *LoggingInterceptor {
	return &LoggingInterceptor{
		logger: logger.GetLogger(),
	}
}

func (i *LoggingInterceptor) PreHandle(ctx spinectx.Ctx, meta core.HandlerMeta) error {
	start := time.Now()
	ctx.ExecutionContext().Set("request_start", start)

	fields := []zap.Field{zap.Time("timestamp", start)}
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

	i.logger.Info("Request started", fields...)

	return nil
}

func (*LoggingInterceptor) PostHandle(spinectx.Ctx, core.HandlerMeta) {}

func (*LoggingInterceptor) BeforeResponse(spinectx.Ctx, core.HandlerMeta, error) error {
	return nil
}

func (i *LoggingInterceptor) AfterCompletion(ctx spinectx.Ctx, meta core.HandlerMeta, err error) {
	start := time.Now()
	if startAny, ok := ctx.ExecutionContext().Get("request_start"); ok {
		if startTime, ok := startAny.(time.Time); ok {
			start = startTime
		}
	}

	duration := time.Since(start)

	fields := []zap.Field{zap.Duration("duration", duration)}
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

	if err != nil {
		i.logger.Error("Request failed", append(fields, zap.Error(err))...)
		return
	}

	i.logger.Info("Request completed", fields...)
}
