package connect

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"gitee.com/starlink-world/astro-im/config"
	"gitee.com/starlink-world/astro-im/pkg/logger"

	"github.com/go-redis/redis/v8"
	"go.uber.org/zap"
)

type CacheUserInfo struct {
	UUID                string `json:"uuid"`
	PUuid               string `json:"p_uuid"`
	Token               string `json:"token"`
	Email               string `json:"email"`
	Created             int64  `json:"created"`
	Updated             int64  `json:"updated"`
	IdxEmailHash        string `json:"idx_email_hash"`         // 检索邮箱哈希
	Image               string `json:"image"`                  // 头像
	Name                string `json:"name"`                   // 昵称
	Desc                string `json:"desc"`                   // 简介
	Source              string `json:"source"`                 // 来源
	ArtJson             string `json:"art_json"`               // 艺术家json字段
	BindGoogleAuthState bool   `json:"bind_google_auth_state"` // 是否谷歌验证绑定
}

// 获取登陆用户信息
func Auth(uuid, token, source string) (bool, error) {
	redisKey := fmt.Sprintf("user:string:user_info:%s:%s", source, uuid)

	resUserInfo, err := config.GlobalConf.RedisConn.Get(context.Background(), redisKey).Result()
	if err != nil && err != redis.Nil {
		logger.Error("[Auth] RedisConn.Get err", zap.Error(err))
		return false, errors.New("service error")
	}
	var data CacheUserInfo
	if resUserInfo != "" {
		if err = json.Unmarshal([]byte(resUserInfo), &data); err != nil {
			logger.Error("[Auth] json.Unmarshal err", zap.Error(err))
			return false, errors.New("service error")
		}
	}

	if data.Token == "" || data.Token != token {
		return false, errors.New("no auth")
	}

	return true, nil
}
