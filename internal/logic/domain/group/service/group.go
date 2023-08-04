package service

import (
	"encoding/json"
	"gitee.com/starlink-world/astro-im/config"
	"gitee.com/starlink-world/astro-im/internal/logic/domain/group/entity"
	"gitee.com/starlink-world/astro-im/internal/logic/domain/group/repo"
	"gitee.com/starlink-world/astro-im/internal/logic/domain/message/model"
	msg_repo "gitee.com/starlink-world/astro-im/internal/logic/domain/message/repo"
	"gitee.com/starlink-world/astro-im/internal/logic/domain/message/service"
	"gitee.com/starlink-world/astro-im/internal/logic/reqs"
	"github.com/pkg/errors"
	"time"
)

// CreateOneGroup 创建群组
func CreateOneGroup(req reqs.CreateGroupReq) error {
	if len(req.Members) < 2 {
		return config.ApiErrMembersNotEnough
	}

	group := entity.CreateGroup(req)

	if err := repo.GroupRepo.Save(group); err != nil {
		return err
	}

	config.GlobalConf.AvatarTaskChan <- group.GUuid

	msg := model.GroupNoticeMsgRule{
		Text:            "you invited {1} to join the group chat",
		Rule:            map[string][]string{"{1}": req.Members},
		FromServerToOne: true,
	}

	msgByte, err := json.Marshal(msg)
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
		From:             group.GUuid,
		MessageID:        now,
		Target:           req.OUuid,
		Timestamp:        now,
		Content:          protoMessageContent,
	}

	protoMessageByte, err := json.Marshal(protoMessage)
	if err != nil {
		return errors.Wrapf(config.ApiErrServer, "[提示]CreateOneGroup json.Marshal err\n[详情]%v\n", err)
	}

	sendMsgReq := reqs.SendMessageReq{
		FromUuid:     group.GUuid,
		ReceiverUuid: req.OUuid,
		Content:      string(protoMessageByte),
	}

	return service.SendMessage(sendMsgReq, true)
}

// QueryGroupMember 查询群组成员
func QueryGroupMember(req reqs.QueryGroupMembersReq) ([]reqs.QueryGroupMembersRes, error) {
	return repo.GroupUserRepo.QueryMembers(req)
}

// QueryGroupInfo 查询群组信息
func QueryGroupInfo(req reqs.QueryGroupInfoReq) (*entity.Group, error) {
	return repo.GroupRepo.Get(req.GUuid)
}

func PullGroupsLastOfflineMsg(req reqs.PullGroupsLastOfflineMsgReq) ([]reqs.PullGroupsLastOfflineMsgRes, error) {
	return msg_repo.MessageRepo.PullGroupsLastOfflineMsg(req)
}

func PullGroupsTotalOfflineMsg(req reqs.PullGroupsTotalOfflineMsgReq) (*reqs.PullGroupsTotalOfflineMsgRes, error) {
	return msg_repo.MessageRepo.PullGroupsTotalOfflineMsg(req)
}
