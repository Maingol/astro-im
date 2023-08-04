package config

import (
	ut "github.com/go-playground/universal-translator"
	"github.com/go-redis/redis/v8"
	"gorm.io/gorm"
)

type GlobalConfig struct {
	// 全局toml配置文件
	ConfToml *CToml

	// 全局mysql连接池柜柄
	MysqlConn *gorm.DB

	// 全局redis连接池柜柄
	RedisConn *redis.Client

	// 表单验证的通用翻译器
	T ut.Translator

	// 拼接九宫格头像
	AvatarTaskChan chan string
}

var GlobalConf *GlobalConfig
