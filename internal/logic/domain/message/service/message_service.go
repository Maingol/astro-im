package service

import (
	"gitee.com/starlink-world/astro-im/internal/connect"
	"gitee.com/starlink-world/astro-im/internal/logic/domain/message/model"
	"gitee.com/starlink-world/astro-im/internal/logic/domain/message/repo"
	"gitee.com/starlink-world/astro-im/internal/logic/reqs"
	"github.com/sony/sonyflake"

	"gitee.com/starlink-world/astro-im/pkg/proto/pb"
	"time"
)

const MessageLimit = 50 // 最大消息同步数量

const MaxSyncBufLen = 65536 // 最大字节数组长度

type messageService struct{}

var MessageService = new(messageService)

// SendToUser 将消息发送给用户
func SendToUser(req reqs.SendMessageToFriendReq, isPersist bool) error {
	var (
		seq int64 = 0
		err error
	)

	nowMili := time.Now().UnixMilli()

	msg := &pb.Message{
		Code:     int32(pb.PushCode_PC_USER_MESSAGE),
		Content:  []byte(req.Content),
		SendTime: nowMili,
		Status:   pb.MessageStatus_MS_NORMAL,
	}

	if isPersist {
		// 可以认为，序列号是后端给的，自增
		seq, err = SeqService.GetUserNext(req.ReceiverUuid)
		if err != nil {
			return err
		}

		msg.Seq = seq

		snowflake := sonyflake.NewSonyflake(sonyflake.Settings{})
		id, err := snowflake.NextID()
		if err != nil {
			return err
		}

		msg.MessageId = int64(id)

		selfMessage := model.Message{
			MessageId: int64(id),
			FromUuid:  req.FromUuid,
			ToUuid:    req.ReceiverUuid,
			RequestId: nowMili,
			Code:      int32(pb.PushCode_PC_USER_MESSAGE),
			Content:   []byte(req.Content),
			Seq:       seq,
			SendTime:  time.Unix(0, nowMili*1000000),
			Status:    int32(pb.MessageStatus_MS_NORMAL),
		}
		err = repo.MessageRepo.Save(selfMessage)
		if err != nil {
			return err
		}
	}

	// 获取设备对应的TCP连接
	sConn := connect.GetConn(req.FromUuid)
	if sConn == nil {
		// 消息接收者不在线
		return nil
	}

	sConn.Send(pb.PackageType_PT_MESSAGE, nowMili, msg, nil)

	// 获取设备对应的TCP连接
	rConn := connect.GetConn(req.ReceiverUuid)
	if rConn == nil {
		// 消息接收者不在线
		return nil
	}

	rConn.Send(pb.PackageType_PT_MESSAGE, nowMili, msg, nil)

	return nil
}
