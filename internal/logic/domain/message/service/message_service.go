package service

import (
	"gitee.com/starlink-world/astro-im/config"
	"gitee.com/starlink-world/astro-im/internal/connect"
	"gitee.com/starlink-world/astro-im/internal/logic/domain/message/model"
	"gitee.com/starlink-world/astro-im/internal/logic/domain/message/repo"
	"gitee.com/starlink-world/astro-im/internal/logic/reqs"
	"gitee.com/starlink-world/astro-im/pkg/proto/pb"
	"github.com/pkg/errors"
	"github.com/sony/sonyflake"
	"time"
)

const MessageLimit = 50 // 最大消息同步数量

const MaxSyncBufLen = 65536 // 最大字节数组长度

type messageService struct{}

var MessageService = new(messageService)

// SendMessage 将消息发送给用户
func SendMessage(req reqs.SendMessageReq, isPersist, fromServer bool, msgType pb.PushCode) error {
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

	// 可以认为，序列号是后端给的，自增
	seq, err = SeqService.GetUserNext(req.ReceiverUuid)
	if err != nil {
		return err
	}
	msg.Seq = seq

	snowflake := sonyflake.NewSonyflake(sonyflake.Settings{})
	id, err := snowflake.NextID()
	if err != nil {
		return errors.Wrapf(config.ApiErrServer, "[提示]snowflake.NextID() err\n[详情]%v\n", err)
	}
	msg.MessageId = int64(id)

	if isPersist {
		selfMessage := model.Message{
			MessageId: int64(id),
			FromUuid:  req.FromUuid,
			ToUuid:    req.ReceiverUuid,
			RequestId: nowMili,
			Code:      int32(msgType),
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

	// 获取发送者对应的ws连接
	if !fromServer {
		sConn := connect.GetConn(req.FromUuid)
		if sConn == nil {
			// 消息发送者不在线，直接返回
			return nil
		}
		sConn.Send(pb.PackageType_PT_MESSAGE, nowMili, msg, nil)
	}
	// 获取接收者对应的ws连接
	rConn := connect.GetConn(req.ReceiverUuid)
	if rConn == nil {
		// 消息接收者不在线，离线消息存到redis
		if err = repo.MessageRepo.SaveOfflineMsg(req.ReceiverUuid, msg, nowMili); err != nil {
			return err
		}
		return nil
	}

	rConn.Send(pb.PackageType_PT_MESSAGE, nowMili, msg, nil)

	return nil
}

// GetMessageList 将消息发送给用户
func GetMessageList(req reqs.GetMsgListReq) ([]byte, error) {
	return repo.MessageRepo.GetMessages(req)
}

// GetOfflineMsg 拉取离线消息
func GetOfflineMsg(req reqs.GetOfflineMsgListReq) (reqs.GetOfflineMsgRes, error) {
	return repo.MessageRepo.GetOfflineMsg(req)
}
