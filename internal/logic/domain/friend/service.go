package friend

import (
	"fmt"
	"gitee.com/starlink-world/astro-im/config"
	"gitee.com/starlink-world/astro-im/internal/connect"
	"gitee.com/starlink-world/astro-im/internal/logic/domain/user"
	"gitee.com/starlink-world/astro-im/internal/logic/reqs"
	"gitee.com/starlink-world/astro-im/pkg/proto/pb"
	"github.com/pkg/errors"
	"google.golang.org/protobuf/proto"
	"time"
)

type service struct{}

var Service = new(service)

// AddFriend 添加好友
func AddFriend(req reqs.AddFriendReq) error {
	friend, err := Repo.Get(req.SenderUUID, req.TargetUUID)
	if err != nil {
		return err
	}
	if friend != nil {
		if friend.Status == FriendStatusBlock {
			return errors.Wrap(config.ApiErrAlreadyBlock, "[提示]已把对方拉黑")
		}
		if friend.Status == FriendStatusBlocked {
			return errors.Wrap(config.ApiErrAlreadyBlocked, "[提示]已被对方拉黑")
		}
		if friend.Status == FriendStatusApply {
			return nil
		}
		if friend.Status == FriendStatusAgree || friend.Status == FriendStatusAgreed {
			return errors.Wrap(config.ApiErrAlreadyIsFriend, "[提示]对方已经是自己的好友")
		}
	}

	now := time.Now()
	err = Repo.Save(&Friend{
		UserId:     req.SenderUUID,
		FriendId:   req.TargetUUID,
		Remarks:    req.Remarks,
		Reason:     req.Reason,
		Status:     FriendStatusApply,
		CreateTime: now,
		UpdateTime: now,
	})
	if err != nil {
		return err
	}

	resp, err := user.Repo.GetUserInfoByUUID(req.SenderUUID)
	if err != nil {
		return err
	}

	nickName := resp.Name
	if resp.Name == "" {
		nickName = resp.Email
	}

	content, err := proto.Marshal(&pb.AddFriendPush{
		FriendId:    req.SenderUUID,
		Nickname:    nickName,
		AvatarUrl:   resp.Image,
		Description: req.Reason,
	})

	nowMili := now.UnixMilli()
	message := pb.Message{
		Code:     int32(pb.PushCode_PC_ADD_FRIEND),
		Content:  content,
		SendTime: nowMili,
	}

	// todo 保存好友申请的消息

	// 获取设备对应的TCP连接
	conn := connect.GetConn(req.TargetUUID)
	if conn == nil {
		// 消息接收者不在线
		return nil
	}

	conn.Send(pb.PackageType_PT_MESSAGE, nowMili, &message, nil)

	return nil
}

// DeleteFriend 删除好友
func DeleteFriend(req reqs.DeleteFriendReq) error {
	return Repo.Delete(req)
}

// BlockFriend 拉黑好友
func BlockFriend(req reqs.BlockFriendReq) error {
	return Repo.Block(req)
}

// GetBlackList 用户查询黑名单列表
func GetBlackList(req reqs.GetBlackListReq) ([]user.BriefUser, error) {
	return Repo.BlackList(req)
}

// BlackListRemove 移出黑名单列
func BlackListRemove(req reqs.BlackListRemoveReq) error {
	return Repo.BlackListRemove(req)
}

// AgreeAddFriend 同意添加好友
func AgreeAddFriend(req reqs.AcceptFriendApplyReq) error {
	fmt.Println("~~~~~~~~~~~~~AgreeAddFriend start")
	// 获取申请者的好友信息
	friend, err := Repo.Get(req.SenderUUID, req.TargetUUID)
	if err != nil {
		return err
	}
	fmt.Println("~~~AgreeAddFriend~~~~~~~~~~~1~~~~~~~~~~")
	if friend == nil {
		return errors.Wrapf(config.ApiErrBadRequest, "[提示] 未找到对应的申请信息")
	}
	fmt.Println("~~~AgreeAddFriend~~~~~~~~~~~2~~~~~~~~~~")
	if friend.Status != FriendStatusApply {
		return nil
	}
	fmt.Println("~~~AgreeAddFriend~~~~~~~~~~~3~~~~~~~~~~")

	// 更新申请者的好友信息
	now := time.Now()
	friend.Status = FriendStatusAgreed
	friend.UpdateTime = now
	err = Repo.Save(friend)
	if err != nil {
		return err
	}
	fmt.Println("~~~AgreeAddFriend~~~~~~~~~~~4~~~~~~~~~~")

	// 添加接受者的好友信息
	err = Repo.Save(&Friend{
		UserId:     req.TargetUUID,
		FriendId:   req.SenderUUID,
		Remarks:    req.Remarks,
		Status:     FriendStatusAgree,
		CreateTime: now,
		UpdateTime: now,
	})
	if err != nil {
		return err
	}
	fmt.Println("~~~AgreeAddFriend~~~~~~~~~~~5~~~~~~~~~~")

	resp, err := user.Repo.GetUserInfoByUUID(req.TargetUUID)
	if err != nil {
		return err
	}
	fmt.Println("~~~AgreeAddFriend~~~~~~~~~~~6~~~~~~~~~~")

	nickName := resp.Name
	if resp.Name == "" {
		nickName = resp.Email
	}

	content, err := proto.Marshal(&pb.AgreeAddFriendPush{
		FriendId:  req.TargetUUID,
		Nickname:  nickName,
		AvatarUrl: resp.Image,
	})

	nowMili := now.UnixMilli()
	message := pb.Message{
		Code:     int32(pb.PushCode_PC_AGREE_ADD_FRIEND),
		Content:  content,
		SendTime: nowMili,
	}
	fmt.Println("~~~AgreeAddFriend~~~~~~~~~~~7~~~~~~~~~~")

	// 获取设备对应的TCP连接
	conn := connect.GetConn(req.SenderUUID)
	if conn == nil {
		return nil
	}

	fmt.Println("~~~AgreeAddFriend~~~~~~~~~~~8~~~~~~~~~~")

	conn.Send(pb.PackageType_PT_MESSAGE, nowMili, &message, nil)
	return nil
}

// GetFriendsInfo 获取好友列表
func GetFriendsInfo(req reqs.GetFriendListReq) ([]*reqs.GetFriendListResOne, error) {
	return Repo.GetFriends(req.UUID)
}

// GetFriendsInfo 获取好友申请列表
func GetFriendsApplyInfo(req reqs.GetFriendApplyListReq) ([]*reqs.GetFriendApplyListResOne, error) {
	return Repo.GetFriendsApply(req.UUID)
}
