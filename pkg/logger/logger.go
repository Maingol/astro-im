package logger

import (
	"gitee.com/starlink-world/astro-im/config"
	"gitee.com/starlink-world/astro-im/pkg/logger/mglog"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var (
	Logger *zap.Logger
)

func InitZapLogger() {
	var toStdOut bool
	if config.GlobalConf.ConfToml.Domain.LogToConsole {
		toStdOut = true
	}

	logConf := &mglog.LogConfig{
		ToStdOut:          toStdOut,
		LogLevel:          "debug",
		WithCaller:        true,
		DisableStacktrace: false,
		MaxAge:            8,
		RotateByTime:      true,
		RotationMinutes:   30,
	}
	Logger = mglog.NewMGZapLog(logConf).GetLogger()
}

func GetCtxLogger(ctx *gin.Context) *zap.Logger {
	ctxLogger, _ := ctx.Get("CtxLogger")
	return ctxLogger.(*zap.Logger)
}

func Debug(msg string, fields ...zapcore.Field) {
	Logger.Debug(msg, fields...)
}

func Error(msg string, fields ...zapcore.Field) {
	Logger.Error(msg, fields...)
}

func Info(msg string, fields ...zapcore.Field) {
	Logger.Info(msg, fields...)
}

func Warn(msg string, fields ...zapcore.Field) {
	Logger.Warn(msg, fields...)
}

func WithFields(fields ...zap.Field) *zap.Logger {
	return Logger.With(fields...)
}

func WithField(field zap.Field) *zap.Logger {
	return Logger.With(field)
}
