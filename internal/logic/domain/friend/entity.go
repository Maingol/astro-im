package friend

import "time"

const (
	FriendStatusApply   = 0 // 待验证
	FriendStatusAgreed  = 1 // 好友申请被接受
	FriendStatusAgree   = 2 // 接受好友申请
	FriendStatusBlock   = 3 // 已把对方拉黑
	FriendStatusBlocked = 4 // 已被对方拉黑
)

type Friend struct {
	Id         int64
	UserId     string
	FriendId   string
	Remarks    string
	Reason     string
	Extra      string
	Status     int
	CreateTime time.Time
	UpdateTime time.Time
}

func (Friend) TableName() string {
	return "friend"
}
