package connect

import (
	"gitee.com/starlink-world/astro-im/config"
	"gitee.com/starlink-world/astro-im/pkg/logger"
	"go.uber.org/zap"
	"net/http"
)

// StartHttpServer 启动Http服务器
func StartHttpServer(httpServer *http.Server, conf *config.GlobalConfig) error {
	domainConf := conf.ConfToml.Domain

	logger.Info("http server start", zap.String("addr", httpServer.Addr))

	var err error
	if domainConf.HttpsMode {
		err = httpServer.ListenAndServeTLS(domainConf.HttpsPem, domainConf.HttpsKey)
	} else {
		err = httpServer.ListenAndServe()
	}

	return err
}
