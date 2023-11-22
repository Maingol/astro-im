package service

import (
	"gitee.com/starlink-world/astro-im/config"
	"gitee.com/starlink-world/astro-im/internal/logic/domain/group/entity"
	"gitee.com/starlink-world/astro-im/internal/logic/domain/group/repo"
	"gitee.com/starlink-world/astro-im/internal/logic/domain/message/model"
	msg_repo "gitee.com/starlink-world/astro-im/internal/logic/domain/message/repo"
	"gitee.com/starlink-world/astro-im/internal/logic/domain/message/service"
	"gitee.com/starlink-world/astro-im/internal/logic/reqs"
	"strings"
)

const LimitGroupMemNum = 500

// CreateOneGroup 创建群组
func CreateOneGroup(req reqs.CreateGroupReq) (string, error) {
	if len(req.Members) < 2 {
		return "", config.ApiErrMembersNotEnough
	}

	if len(req.Members)+1 >= LimitGroupMemNum {
		return "", config.ApiErrGroupMembersNumLimited
	}

	group := entity.CreateGroup(req)

	if err := repo.GroupRepo.Save(group); err != nil {
		return "", err
	}

	config.GlobalConf.AvatarTaskChan <- group.GUuid

	msgRule := model.GroupNoticeMsgRule{
		Text:      "you invited {1} to join the group chat",
		Rule:      map[string][]string{"{1}": req.Members},
		WhiteUuid: req.OUuid,
	}

	if err := service.SendGroupNoticeMsg(group.GUuid, &msgRule); err != nil {
		return "", err
	}

	return group.GUuid, nil
}

func DisbandGroup(req reqs.DisbandGroupReq) error {
	msgRule := model.GroupNoticeMsgRule{
		Text: "{1} disbanded the group chat",
		Rule: map[string][]string{"{1}": {req.OUuid}},
	}

	// 因为执行Disband后群组和成员信息就全部真删了，所以这里要提前发送
	if err := service.SendGroupNoticeMsg(req.GUuid, &msgRule); err != nil {
		return err
	}

	return repo.GroupRepo.Disband(req)
}

func LeaveGroup(req reqs.LeaveGroupReq) error {
	/*
		群主退群，转让群主，不通知。普通成员退群，只通知给群主
	*/
	oUuid, err := repo.GroupUserRepo.GetGroupOwner(req.GUuid)
	if err != nil {
		return err
	}

	if err = repo.GroupRepo.Leave(req); err != nil {
		return err
	}

	config.GlobalConf.AvatarTaskChan <- req.GUuid

	msgRule := model.GroupNoticeMsgRule{
		Text:      "{1} leaved the group chat",
		Rule:      map[string][]string{"{1}": {req.LUuid}},
		WhiteUuid: oUuid,
	}

	return service.SendGroupNoticeMsg(req.GUuid, &msgRule)
}

func UploadSS(req reqs.UploadSSReq) error {
	return repo.GroupUserRepo.UploadSS(req)
}

func QuerySS(req reqs.QuerySSReq) (*entity.GroupUser, error) {
	return repo.GroupUserRepo.QuerySS(req)
}

func AddGroupMembers(req reqs.AddGroupMembersReq) error {
	groupInfo, err := repo.GroupRepo.Get(req.GUuid)
	if err != nil {
		return err
	}

	if int32(len(req.Members))+groupInfo.UserNum >= LimitGroupMemNum {
		return config.ApiErrGroupMembersNumLimited
	}

	if err := repo.GroupUserRepo.AddGroupMembers(req); err != nil {
		return err
	}

	msgRule := model.GroupNoticeMsgRule{
		Text: "{1} invited {2} to join the group chat",
		Rule: map[string][]string{"{1}": {req.Inviter}, "{2}": req.Members},
	}

	return service.SendGroupNoticeMsg(req.GUuid, &msgRule)
}

func DeleteGroupMember(req reqs.DeleteGroupMemberReq) error {
	group, err := repo.GroupUserRepo.DeleteGroupMember(req)
	if err != nil {
		return err
	}

	config.GlobalConf.AvatarTaskChan <- group.GUuid

	msgRule := model.GroupNoticeMsgRule{
		Text: "{1} removed {2} from the group chat.",
		Rule: map[string][]string{"{1}": {req.Admin}, "{2}": req.Members},
	}

	return service.SendGroupNoticeMsg(group.GUuid, &msgRule)
}

// QueryGroupMember 查询群组成员
func QueryGroupMember(req reqs.QueryGroupMembersReq) ([]reqs.QueryGroupMembersRes, error) {
	return repo.GroupUserRepo.QueryMembers(req)
}

// QueryGroupInfo 查询群组信息
func QueryGroupInfo(req reqs.QueryGroupInfoReq) (*entity.GroupWithMemberType, error) {
	group, err := repo.GroupRepo.Get(req.GUuid)
	if err != nil {
		return nil, err
	}

	groupUser, err := repo.GroupUserRepo.Get(req.GUuid, req.MUuid)
	if err != nil {
		return nil, err
	}

	return &entity.GroupWithMemberType{
		Group:      *group,
		MemberType: groupUser.MemberType,
	}, nil
}

// QueryGroupMemberInfo 查询某个群成员的信息
func QueryGroupMemberInfo(req reqs.QueryGroupInfoReq) (*entity.GroupUser, error) {
	return repo.GroupUserRepo.Get(req.GUuid, req.MUuid)
}

// UpdateGroupInfo 更新群组信息
func UpdateGroupInfo(req reqs.UpdateGroupInfoReq) error {
	group, err := repo.GroupRepo.Update(req)
	if err != nil {
		return err
	}

	if strings.TrimSpace(req.GName) != "" {
		msgRule := model.GroupNoticeMsgRule{
			Text: `{1} changed the group name to ` + req.GName,
			Rule: map[string][]string{"{1}": {req.MUuid}},
		}

		if err := service.SendGroupNoticeMsg(req.GUuid, &msgRule); err != nil {
			return err
		}
	}

	if strings.TrimSpace(req.GIntroduction) != "" {
		msgRule := model.GroupNoticeMsgRule{
			Text: `{1} updated the group announcement`,
			Rule: map[string][]string{"{1}": {req.MUuid}},
		}

		if err := service.SendGroupNoticeMsg(req.GUuid, &msgRule); err != nil {
			return err
		}
	}

	if err := service.SendGroupInfoUpdatedNoticeMsg(reqs.SendMessageReq{
		FromUuid:     req.GUuid,
		ReceiverUuid: req.GUuid,
	}, *group); err != nil {
		return err
	}

	return nil
}

func PullGroupsLastOfflineMsg(req reqs.PullGroupsLastOfflineMsgReq) ([]reqs.PullGroupsLastOfflineMsgRes, error) {
	return msg_repo.MessageRepo.PullGroupsLastOfflineMsg(req)
}

func PullGroupsTotalOfflineMsg(req reqs.PullGroupsTotalOfflineMsgReq) (*reqs.PullGroupsTotalOfflineMsgRes, error) {
	return msg_repo.MessageRepo.PullGroupsTotalOfflineMsg(req)
}

func PullGroupsPartOfflineMsg(req reqs.PullGroupsPartOfflineMsgReq) (*reqs.PullGroupsPartOfflineMsgRes, error) {
	return msg_repo.MessageRepo.PullGroupsPartOfflineMsg(req)
}
