package middleware

import (
	"gitee.com/starlink-world/astro-im/config"
	"gitee.com/starlink-world/astro-im/internal/connect"
	"github.com/gin-gonic/gin"
	"net/http"
)

// 校验是否登陆
func CheckLogin() gin.HandlerFunc {
	return func(c *gin.Context) {
		uuid := QueryPostString(c, "uuid")
		token := QueryPostString(c, "token")
		source := QueryPostString(c, "source")

		isPass, err := connect.Auth(uuid, token, source)
		if err != nil || !isPass {
			c.JSON(http.StatusOK, config.ApiErrAuthFailed)
			c.Abort()
			return
		}
	}
}

// 获取字符串值
func QueryPostString(c *gin.Context, key string) string {
	v := c.Query(key)
	if v == "" {
		v = c.PostForm(key)
	}

	return v
}
