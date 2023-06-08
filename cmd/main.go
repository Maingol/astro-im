package main

import (
	"github.com/urfave/cli/v2"
	"os"

	"gitee.com/starlink-world/astro-im/pkg/logger"
	"gitee.com/starlink-world/astro-im/pkg/version"
	"go.uber.org/zap"
)

// @title          APP活动 API
// @version        1.0
// @description    APP活动API 0.1.0
// @termsOfService http://swagger.io/terms/
// @contact.name   yangping&&longjianwei
// @contact.url    http://www.swagger.io/support
// @contact.email  yangping@starlink-world.cn

// @license.name Apache 2.0
// @license.url  http://www.apache.org/licenses/LICENSE-2.0.html

func main() {
	app := &cli.App{
		Name:                   "Astro-IM Service",
		Version:                version.FormatVersion(),
		UseShortOptionHandling: true,
		Flags:                  RootFlags,
		Action:                 appRun,
	}

	err := app.Run(os.Args)
	if err != nil {
		logger.Error("Cross Service setup failed", zap.Error(err))
	}
}
