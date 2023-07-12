package repo

import (
	"context"
	"gitee.com/starlink-world/astro-im/config"
	"gitee.com/starlink-world/astro-im/pkg/gerrors"
	"strconv"
)

const (
	ConfirmACKKey = "last_confirmed_seq:"
)

type deviceACKRepo struct{}

var DeviceACKRepo = new(deviceACKRepo)

// Set 设置设备同步序列号
func (c *deviceACKRepo) Set(userId, target string, ack int64) error {
	rds := config.GlobalConf.RedisConn
	_, err := rds.HSet(context.Background(), ConfirmACKKey+userId, target, ack).Result()

	if err != nil {
		return gerrors.WrapError(err)
	}
	return nil
}

func (c *deviceACKRepo) Get(userId string) (map[string]int64, error) {
	rds := config.GlobalConf.RedisConn

	result, err := rds.HGetAll(context.Background(), ConfirmACKKey+userId).Result()
	if err != nil {
		return nil, gerrors.WrapError(err)
	}

	acks := make(map[string]int64, len(result))
	for k, v := range result {
		ack, _ := strconv.ParseInt(v, 10, 64)
		acks[k] = ack
	}
	return acks, nil
}
