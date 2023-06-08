package service

import (
	"gitee.com/starlink-world/astro-im/internal/logic/domain/message/repo"
)

type seqService struct{}

var SeqService = new(seqService)

// GetUserNext 获取下一个序列号
func (*seqService) GetUserNext(userId string) (int64, error) {
	return repo.SeqRepo.Incr(repo.SeqObjectTypeUser, userId)
}
