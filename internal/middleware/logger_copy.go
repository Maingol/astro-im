package middleware

import (
	"gitee.com/starlink-world/astro-im/pkg/logger"
	"github.com/gin-gonic/gin"
	"strconv"
	"time"
)

func SetCtxLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		aLogger := logger.Logger
		ctxLogger := &logger.CtxLogger{ALogger: aLogger}
		logIdStr := c.Request.Header.Get("logId")
		if c.Request.Header.Get("logId") != "" {
			logId, _ := strconv.ParseInt(logIdStr, 10, 64)
			ctxLogger.SetLogId(logId)
		} else {
			ctxLogger.SetLogId(time.Now().UnixNano() / 1000000)
		}
		c.Set("CtxLogger", ctxLogger)
		c.Next()
	}
}
