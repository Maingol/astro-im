package main

import (
	"gitee.com/starlink-world/astro-im/config"
	"gitee.com/starlink-world/astro-im/internal/service"
	"gitee.com/starlink-world/astro-im/internal/task"
	"gitee.com/starlink-world/astro-im/pkg/logger"
	"github.com/urfave/cli/v2"
	"go.uber.org/zap"
)

var conf string

var RootFlags = []cli.Flag{
	&cli.StringFlag{
		Name:        "conf",
		Aliases:     nil,
		Usage:       "Server start conf",
		Value:       "./config/setup/local/conf_dev.toml",
		Destination: &conf,
	},
}

func appRun(c *cli.Context) error {
	// 初始化 & 获取配置文件
	servConfig, err := config.GetConf(c.String("conf"))
	if err != nil {
		logger.Error("service config error", zap.Error(err))
		return err
	}
	config.GlobalConf = servConfig

	// 执行群头像拼接任务
	go task.RunTaskMakeGroupAvatar()

	s := service.NewServers(servConfig)
	if err := s.Start(); err != nil {
		logger.Error("service start failed", zap.Error(err))
		return err
	}
	return nil
}
