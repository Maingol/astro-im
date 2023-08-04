package config

import (
	"fmt"
	"github.com/BurntSushi/toml"
)

type ServiceConfig struct {
	Config *GlobalConfig
}

// 初始化 & 获取配置
func GetConf(configFile string) (*GlobalConfig, error) {
	serviceConfig := &ServiceConfig{}
	serviceConfig.Config = &GlobalConfig{}
	if err := serviceConfig.Init(configFile); err != nil {
		return nil, err
	}
	return serviceConfig.Config, nil
}

func (c *ServiceConfig) Init(confFile string) error {
	fmt.Println("读取配置文件", confFile)

	c.Config.ConfToml = &CToml{}
	// toml文件配置初始化
	if err := c.InitConfToml(confFile); err != nil {
		return err
	}

	// 初始化mysql
	var err error
	c.Config.MysqlConn, err = InitMysql(c.Config.ConfToml.Mysql["user"])
	if err != nil {
		return err
	}
	// 是否开启调试模式
	if c.Config.ConfToml.Domain.Mode == "debug" {
		c.Config.MysqlConn = c.Config.MysqlConn.Debug()
	}

	// 初始化redis
	c.Config.RedisConn, err = InitRedis(c.Config.ConfToml.Redis["user"])
	if err != nil {
		return err
	}

	// 初始化channel
	c.Config.AvatarTaskChan = make(chan string, 10240)
	return nil
}

// 设置配置文件
func (c *ServiceConfig) InitConfToml(confFile string) error {
	if _, err := toml.DecodeFile(confFile, c.Config.ConfToml); err != nil {
		return err
	}
	return nil
}
