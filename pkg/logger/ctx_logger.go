package logger

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type CtxLogger struct {
	ALogger *zap.Logger
	LogId   int64
}

func (l *CtxLogger) SetLogId(id int64) {
	l.LogId = id
}

func (l *CtxLogger) Debug(msg string, fields ...zapcore.Field) {
	fields = append(fields, zap.Int64("log_id", l.LogId))
	l.ALogger.Debug(msg, fields...)
}

func (l *CtxLogger) Errorf(template string, args ...interface{}) {
	template = fmt.Sprintf("log_id: %v%v", l.LogId, template)
	l.ALogger.Sugar().Errorf(template, args...)
}

func (l *CtxLogger) Debugf(template string, args ...interface{}) {
	template = fmt.Sprintf("log_id: %v%v", l.LogId, template)
	l.ALogger.Sugar().Debugf(template, args...)
}

func (l *CtxLogger) Info(msg string, fields ...zapcore.Field) {
	fields = append(fields, zap.Int64("log_id", l.LogId))
	l.ALogger.Info(msg, fields...)
}

func (l *CtxLogger) Warn(msg string, fields ...zapcore.Field) {
	fields = append(fields, zap.Int64("log_id", l.LogId))
	l.ALogger.Warn(msg, fields...)
}

func GetCtxLogger(ctx *gin.Context) *CtxLogger {
	ctxLogger, _ := ctx.Get("CtxLogger")
	return ctxLogger.(*CtxLogger)
}
