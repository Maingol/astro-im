package middleware

import (
	"bytes"
	"gitee.com/starlink-world/astro-im/pkg/util"
	"go.uber.org/zap"
	"time"

	"gitee.com/starlink-world/astro-im/pkg/logger"
	"github.com/gin-gonic/gin"
)

type CustomResponseWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

// 日志记录到文件
func LoggerToFile() gin.HandlerFunc {

	return func(c *gin.Context) {
		// 开始时间
		startTime := time.Now()

		// 请求参数  必须放在c.Next()之前
		reqParams := make(map[string]interface{})
		util.RequestParams(c.Request, reqParams)

		// 处理请求
		c.Next()

		// 结束时间
		endTime := time.Now()

		// 执行时间
		latencyTime := endTime.Sub(startTime)

		// 请求方式
		reqMethod := c.Request.Method

		// 请求路由
		reqUri := c.Request.RequestURI

		// 状态码
		statusCode := c.Writer.Status()

		// 请求IP
		clientIP := c.ClientIP()

		// 日志格式
		logger.GetCtxLogger(c).Info("Gin log",
			zap.String("time", latencyTime.String()),
			zap.Int("code", statusCode),
			zap.String("method", reqMethod),
			zap.String("uri", reqUri),
			zap.String("client_ip", clientIP),
			zap.Any("params", reqParams),
		)
	}
}
