package config

import (
	"fmt"
	"github.com/go-redis/redis/v8"
	"golang.org/x/net/context"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"time"
)

// 初始化mysql连接池
func InitMysql(cfg MysqlConf) (*gorm.DB, error) {

	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?charset=%s&parseTime=True&loc=Local",
		cfg.User,
		cfg.Pwd,
		cfg.Host,
		cfg.Port,
		cfg.Db,
		cfg.Charset,
	)
	fmt.Printf("mysql dsn:%s \n", dsn)

	var ormLogger logger.Interface
	if cfg.Debug {
		ormLogger = logger.Default.LogMode(logger.Info)
	} else {
		ormLogger = logger.Default
	}

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: ormLogger,
	})
	if err != nil {
		return nil, err
	}

	idb, err := db.DB()
	if err != nil {
		return nil, err
	}
	idb.SetMaxIdleConns(cfg.MaxIdleCons)
	idb.SetMaxOpenConns(cfg.MaxOpenCons)

	fmt.Println("初始化mysql")

	return db, err
}

// 初始化redis连接池
func InitRedis(redisConf RedisConf) (client *redis.Client, err error) {
	options := &redis.Options{
		Addr:         redisConf.Host + ":" + redisConf.Port,
		Password:     redisConf.Password,
		DialTimeout:  time.Duration(redisConf.DialTimeoutSecond) * time.Second,
		ReadTimeout:  time.Duration(redisConf.ReadTimeoutSecond) * time.Second,
		WriteTimeout: time.Duration(redisConf.WriteTimeoutSecond) * time.Second,
		PoolTimeout:  time.Duration(redisConf.PoolTimeoutSecond) * time.Second,
		PoolSize:     redisConf.PoolSize,
		MinIdleConns: redisConf.MinIdleConn,
		MaxRetries:   redisConf.MaxRetries,
		DB:           redisConf.DefaultDb,
	}

	client = redis.NewClient(options)
	fmt.Printf("go-redis ping:%s:%s\n", redisConf.Host, redisConf.Port)
	pong, err := client.Ping(context.Background()).Result()
	fmt.Printf("go-redis pong:%s:%s:pong:%s:err:%v\n", redisConf.Host, redisConf.Port, pong, err)

	return client, err
}
