package middleware

import (
	"gitee.com/starlink-world/astro-im/config"
	"gitee.com/starlink-world/astro-im/pkg/logger"
	"github.com/gin-gonic/gin"
	"github.com/pkg/errors"
	"net/http"
)

func ErrHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		if length := len(c.Errors); length > 0 {
			// 抽出业务代码中上报过来的错误
			ginError := c.Errors[length-1]
			// 获取ginError对象中的Err成员——携带堆栈信息
			stackErr := ginError.Err
			ctxLogger := logger.GetCtxLogger(c)
			ctxLogger.Errorf("\n---------堆栈跟踪信息---------\n[根因]%+v\n---------堆栈跟踪信息结束---------\n", stackErr)

			var apiErr *config.ApiError
			errors.As(stackErr, &apiErr)
			c.JSON(http.StatusOK, apiErr)
			return
		}
	}
}
