package application

import (
	"time"

	"github.com/janghanul090801/spine-clean-architecture/config"
	"github.com/janghanul090801/spine-clean-architecture/internal/logger"
	"github.com/uptrace/bun"
	"go.uber.org/zap"
)

var appDB *bun.DB

func provideDatabase() *bun.DB {
	return appDB
}

func provideLogger() *zap.Logger {
	return logger.GetLogger()
}

func provideContextTimeout() time.Duration {
	return time.Duration(config.E.ContextTimeout) * time.Second
}
