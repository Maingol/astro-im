package middleware

import (
	"gitee.com/starlink-world/astro-im/pkg/logger"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"strconv"
	"time"
)

func SetCtxLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctxLogger := logger.Logger
		logIdStr := c.Request.Header.Get("logId")
		if c.Request.Header.Get("logId") != "" {
			logId, _ := strconv.ParseInt(logIdStr, 10, 64)
			ctxLogger = logger.WithField(zap.Int64("logId", logId))
		} else {
			ctxLogger = logger.WithField(zap.Int64("logId", time.Now().UnixNano()/1000000))
		}
		c.Set("CtxLogger", ctxLogger)
		c.Next()
	}
}
