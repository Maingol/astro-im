package model

import (
	//"gim/pkg/protocol/pb"
	//"gim/pkg/util"
	"time"
)

// Message 消息
type Message struct {
	Id        int64     // 自增主键
	MessageId int64     // 唯一id
	FromUuid  string    // 发送者uuid
	ToUuid    string    // 接收者uuid
	RequestId int64     // 请求id
	Code      int32     // 推送码
	Content   []byte    // 推送内容
	Seq       int64     // 消息同步序列
	SendTime  time.Time // 消息发送时间
	Status    int32     // 创建时间
}
