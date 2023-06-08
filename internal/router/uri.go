package router

import (
	"fmt"
	"gitee.com/starlink-world/astro-im/internal/logic/api"
	"gitee.com/starlink-world/astro-im/internal/middleware"

	"gitee.com/starlink-world/astro-im/config"
	_ "gitee.com/starlink-world/astro-im/docs" // 这里需要引入本地已生成文档
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func InitRouter(r *gin.Engine) {
	r.GET("/ping", func(c *gin.Context) {
		c.String(200, "pong")
	})

	url := ginSwagger.URL(fmt.Sprintf("%s%v/swagger/doc.json", config.GlobalConf.ConfToml.Domain.SwagIP, config.GlobalConf.ConfToml.Domain.HttpAddr))
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler, url))

	v1 := r.Group("/v1", middleware.CheckLogin())
	{
		// 发送单聊消息
		v1.POST("/chat/send/one", api.SendMessageToFriend)
	}
}
