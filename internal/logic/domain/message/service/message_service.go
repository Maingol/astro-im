package service

import (
	"encoding/json"
	"fmt"
	"gitee.com/starlink-world/astro-im/config"
	"gitee.com/starlink-world/astro-im/internal/connect"
	"gitee.com/starlink-world/astro-im/internal/logic/domain/friend"
	"gitee.com/starlink-world/astro-im/internal/logic/domain/group/entity"
	gu_repo "gitee.com/starlink-world/astro-im/internal/logic/domain/group/repo"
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

func GetMsgType(content string) (int32, error) {
	var pm model.ProtoMessage
	if err := json.Unmarshal([]byte(content), &pm); err != nil {
		return 0, errors.Wrapf(config.ApiErrServer, "[提示]json.Unmarshal err\n[详情]%v\n", err)
	}

	var msgType int32
	if pm.ConversationType == model.ConversationTypeSingle {
		msgType = int32(pb.PushCode_PC_USER_MESSAGE)
	} else if pm.ConversationType == model.ConversationTypeGroup {
		msgType = int32(pb.PushCode_PC_GROUP_MESSAGE)
	}

	return msgType, nil
}

// SendMessageToSingleFriend 将消息发送给用户
func SendMessageToSingleFriend(req reqs.SendMessageReq) error {
	fmt.Println("~~~~~~~~~~~~~~~~~SendMessageToSingleFriend start")
	isFriend, err := friend.Repo.IsFriend(req.FromUuid, req.ReceiverUuid)
	if err != nil {
		return err
	}

	fmt.Println("~~~~~~~~~~~~~~~~~SendMessageToSingleFriend 1")

	noSendToFriend := false
	if !isFriend {
		if req.Content, err = GenerateSingleNoticeMsg(req.ReceiverUuid, req.FromUuid, "the other party is no longer your friend"); err != nil {
			return err
		}
		noSendToFriend = true
		req.FromUuid, req.ReceiverUuid = req.ReceiverUuid, req.FromUuid
	}

	fmt.Println("~~~~~~~~~~~~~~~~~SendMessageToSingleFriend 2")

	nowMili := time.Now().UnixMilli()

	msg := &pb.Message{
		Code:     int32(pb.PushCode_PC_USER_MESSAGE),
		Content:  []byte(req.Content),
		SendTime: nowMili,
		Status:   pb.MessageStatus_MS_NORMAL,
	}

	fmt.Println("~~~~~~~~~~~~~~~~~SendMessageToSingleFriend 3")

	var seq int64 = 0
	// 可以认为，序列号是后端给的，自增
	seq, err = SeqService.GetUserNext(req.ReceiverUuid)
	if err != nil {
		return err
	}
	msg.Seq = seq

	fmt.Println("~~~~~~~~~~~~~~~~~SendMessageToSingleFriend 4")

	snowflake := sonyflake.NewSonyflake(sonyflake.Settings{})
	id, err := snowflake.NextID()
	if err != nil {
		return errors.Wrapf(config.ApiErrServer, "[提示]snowflake.NextID() err\n[详情]%v\n", err)
	}
	msg.MessageId = int64(id) % 10000000000000000 //前端出现了精度丢失，所以保留结果后16位

	fmt.Println("~~~~~~~~~~~~~~~~~SendMessageToSingleFriend 5")

	// 获取发送者对应的ws连接
	sConn := connect.GetConn(req.FromUuid)
	if sConn != nil && !noSendToFriend {
		sConn.Send(pb.PackageType_PT_MESSAGE, nowMili, msg, nil)
	} else {
		if err = repo.MessageRepo.SaveOfflineMsg(req.FromUuid, msg, nowMili); err != nil {
			return err
		}
	}

	fmt.Println("~~~~~~~~~~~~~~~~~SendMessageToSingleFriend 6")

	// 获取接收者对应的ws连接
	rConn := connect.GetConn(req.ReceiverUuid)
	if rConn == nil {
		// 消息接收者不在线，离线消息存到redis
		if err = repo.MessageRepo.SaveOfflineMsg(req.ReceiverUuid, msg, nowMili); err != nil {
			return err
		}
		return nil
	}

	fmt.Println("~~~~~~~~~~~~~~~~~SendMessageToSingleFriend 7")

	rConn.Send(pb.PackageType_PT_MESSAGE, nowMili, msg, nil)

	fmt.Println("~~~~~~~~~~~~~~~~~SendMessageToSingleFriend 8")

	return nil
}

// SendMessageToGroup 将消息发送给群组
func SendMessageToGroup(req reqs.SendMessageReq, msgRule *model.GroupNoticeMsgRule) error {
	nowMili := time.Now().UnixMilli()

	msg := &pb.Message{
		Code:     int32(pb.PushCode_PC_GROUP_MESSAGE),
		Content:  []byte(req.Content),
		SendTime: nowMili,
		Status:   pb.MessageStatus_MS_NORMAL,
	}

	// 可以认为，序列号是后端给的，自增
	seq, err := SeqService.GetUserNext(req.ReceiverUuid)
	if err != nil {
		return err
	}
	msg.Seq = seq

	snowflake := sonyflake.NewSonyflake(sonyflake.Settings{})
	id, err := snowflake.NextID()
	if err != nil {
		return errors.Wrapf(config.ApiErrServer, "[提示]snowflake.NextID() err\n[详情]%v\n", err)
	}
	msg.MessageId = int64(id) % 10000000000000000 //前端出现了精度丢失，所以保留结果后16位

	selfMessage := model.Message{
		MessageId: msg.MessageId,
		FromUuid:  req.FromUuid,
		ToUuid:    req.ReceiverUuid,
		RequestId: nowMili,
		Code:      int32(pb.PushCode_PC_GROUP_MESSAGE),
		Content:   []byte(req.Content),
		Seq:       seq,
		SendTime:  time.Unix(0, nowMili*1000000),
		Status:    int32(pb.MessageStatus_MS_NORMAL),
	}
	err = repo.MessageRepo.Save(selfMessage)
	if err != nil {
		return err
	}

	// 查询所有群成员的uuid
	mUuids, err := gu_repo.GroupUserRepo.QueryMembersUuid(req.ReceiverUuid)
	if err != nil {
		return err
	}

	if msgRule != nil {
		if msgRule.WhiteUuid != "" {
			// 获取发送者对应的ws连接
			sConn := connect.GetConn(msgRule.WhiteUuid)
			if sConn == nil {
				// 消息发送者不在线，直接返回
				return nil
			}
			sConn.Send(pb.PackageType_PT_MESSAGE, nowMili, msg, nil)
			return nil
		}

		if msgRule.BlackUuid != "" {
			for _, uuid := range mUuids {
				if uuid == msgRule.BlackUuid {
					continue
				}
				rConn := connect.GetConn(uuid)
				if rConn != nil {
					rConn.Send(pb.PackageType_PT_MESSAGE, nowMili, msg, nil)
				}
			}
			return nil
		}
	}

	for _, uuid := range mUuids {
		rConn := connect.GetConn(uuid)
		if rConn != nil {
			rConn.Send(pb.PackageType_PT_MESSAGE, nowMili, msg, nil)
		}
	}
	return nil
}

// GenerateSingleNoticeMsg 生成 单聊消息页面 的通知
func GenerateSingleNoticeMsg(from, target, msg string) (string, error) {

	protoMessageContent := model.ProtoMessageContent{
		Type:              model.ContentTypeTipNotification,
		Content:           "the other party is no longer your friend",
		SearchableContent: "the other party is no longer your friend",
	}

	now := time.Now().UnixMilli()
	protoMessage := model.ProtoMessage{
		ConversationType: model.ConversationTypeSingle,
		From:             from,
		MessageID:        now,
		Target:           target,
		Timestamp:        now,
		Content:          protoMessageContent,
	}

	protoMessageByte, err := json.Marshal(protoMessage)
	if err != nil {
		return "", errors.Wrapf(config.ApiErrServer, "[提示]CreateOneGroup json.Marshal err\n[详情]%v\n", err)
	}

	return string(protoMessageByte), nil
}

func SendGroupNoticeMsg(gUuid string, msgRule *model.GroupNoticeMsgRule) error {
	isGroupVisible, err := gu_repo.GroupRepo.IsGroupVisible(gUuid)
	if err != nil {
		return err
	}

	if !isGroupVisible {
		oUuid, err := gu_repo.GroupUserRepo.GetGroupOwner(gUuid)
		if err != nil {
			return err
		}
		msgRule.WhiteUuid = oUuid
	}

	msgByte, err := json.Marshal(msgRule)
	if err != nil {
		return errors.Wrapf(config.ApiErrServer, "[提示]CreateOneGroup json.Marshal err\n[详情]%v\n", err)
	}

	protoMessageContent := model.ProtoMessageContent{
		Type:        model.ContentTypeTipNotification,
		PushContent: string(msgByte),
	}

	now := time.Now().UnixMilli()
	protoMessage := model.ProtoMessage{
		ConversationType: model.ConversationTypeGroup,
		From:             gUuid,
		MessageID:        now,
		Target:           gUuid,
		Timestamp:        now,
		Content:          protoMessageContent,
	}

	protoMessageByte, err := json.Marshal(protoMessage)
	if err != nil {
		return errors.Wrapf(config.ApiErrServer, "[提示]CreateOneGroup json.Marshal err\n[详情]%v\n", err)
	}

	sendMsgReq := reqs.SendMessageReq{
		FromUuid:     gUuid,
		ReceiverUuid: gUuid,
		Content:      string(protoMessageByte),
	}

	return SendMessageToGroup(sendMsgReq, msgRule)
}

func SendGroupInfoUpdatedNoticeMsg(req reqs.SendMessageReq, group entity.Group) error {
	var msgType = int32(pb.PushCode_PC_UPDATE_GROUP)

	msgByte, err := json.Marshal(group)
	if err != nil {
		return errors.Wrapf(config.ApiErrServer, "[提示]json.Marshal err\n[详情]%v\n", err)
	}

	protoMessageContent := model.ProtoMessageContent{
		PushContent: string(msgByte),
	}

	protoMessage := model.ProtoMessage{
		Content: protoMessageContent,
	}

	protoMessageByte, err := json.Marshal(protoMessage)
	if err != nil {
		return errors.Wrapf(config.ApiErrServer, "[提示]SendGroupInfoUpdatedNoticeMsg json.Marshal err\n[详情]%v\n", err)
	}

	msg := &pb.Message{
		Code:    msgType,
		Content: protoMessageByte,
	}

	snowflake := sonyflake.NewSonyflake(sonyflake.Settings{})
	id, err := snowflake.NextID()
	if err != nil {
		return errors.Wrapf(config.ApiErrServer, "[提示]snowflake.NextID() err\n[详情]%v\n", err)
	}
	msg.MessageId = int64(id) % 10000000000000000

	isGroupVisible, err := gu_repo.GroupRepo.IsGroupVisible(req.FromUuid)
	if err != nil {
		return err
	}

	if !isGroupVisible {
		oUuid, err := gu_repo.GroupUserRepo.GetGroupOwner(req.FromUuid)
		if err != nil {
			return err
		}

		rConn := connect.GetConn(oUuid)
		if rConn != nil {
			rConn.Send(pb.PackageType_PT_MESSAGE, time.Now().UnixMilli(), msg, nil)
		}
		return nil
	}

	// 查询所有群成员的uuid
	mUuids, err := gu_repo.GroupUserRepo.QueryMembersUuid(req.ReceiverUuid)
	if err != nil {
		return err
	}

	// 给群里在线的用户发送这条群消息
	for _, uuid := range mUuids {
		rConn := connect.GetConn(uuid)
		if rConn != nil {
			rConn.Send(pb.PackageType_PT_MESSAGE, time.Now().UnixMilli(), msg, nil)
		}
	}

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
