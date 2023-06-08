package service

import (
	"context"
	"gitee.com/starlink-world/astro-im/config"
	"gitee.com/starlink-world/astro-im/internal/connect"
	"gitee.com/starlink-world/astro-im/internal/middleware"
	"gitee.com/starlink-world/astro-im/internal/router"
	"gitee.com/starlink-world/astro-im/pkg/logger"
	"gitee.com/starlink-world/astro-im/pkg/validate"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"net/http"
)

type Servers struct {
	context    *config.GlobalConfig
	httpServer *http.Server
	wsServer   *http.Server
}

func NewServers(config *config.GlobalConfig) *Servers {
	return &Servers{
		context:    config,
		httpServer: new(http.Server),
		wsServer:   new(http.Server),
	}
}

func (s *Servers) Start() error {
	s.httpServer = &http.Server{}

	done := make(chan error, 2)
	stop := make(chan struct{})

	go func() {
		done <- s.runHttp(stop)
	}()

	go func() {
		done <- s.runWs(stop)
	}()

	var stopped bool
	for i := 0; i < cap(done); i++ {
		if err := <-done; err != nil {
			logger.Error("[Start] one server stopped", zap.Error(err))
		}
		if !stopped {
			stopped = true
			close(stop)
		}
	}

	return nil
}

func (s *Servers) runHttp(stop chan struct{}) error {
	go func() {
		<-stop
		if err := s.httpServer.Shutdown(context.Background()); err != nil {
			logger.Error("[runHttp] s.httpServer.Shutdown err", zap.Error(err))
		}
		logger.Warn("[runHttp] http server stopped")
	}()

	// 基础配置
	domainConf := s.context.ConfToml.Domain

	gin.SetMode(domainConf.Mode)

	r := gin.New()

	if err := validate.InitValidator(); err != nil {
		return err
	}

	// 封装后的logger
	r.Use(middleware.SetCtxLogger())

	// 日志中间件
	r.Use(middleware.LoggerToFile())

	// 错误处理
	r.Use(middleware.ErrHandler())

	// 捕获异常
	r.Use(gin.Recovery())

	// 允许跨域
	r.Use(middleware.Cors())

	// 路由
	router.InitRouter(r)

	s.httpServer.Addr = domainConf.HttpAddr
	s.httpServer.Handler = r

	return connect.StartHttpServer(s.httpServer, s.context)
}

func (s *Servers) runWs(stop chan struct{}) error {
	go func() {
		<-stop
		if err := s.wsServer.Shutdown(context.Background()); err != nil {
			logger.Error("[runWs] s.wsServer.Shutdown err", zap.Error(err))
		}
		logger.Warn("[runWs] ws server stopped")
	}()
	return connect.StartWSServer(s.wsServer, s.context)
}
