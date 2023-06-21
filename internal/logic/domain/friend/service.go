package friend

import (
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
		if friend.Status == FriendStatusApply {
			return nil
		}
		if friend.Status == FriendStatusAgree {
			return errors.Wrap(config.ApiErrAlreadyIsFriend, "[提示]对方已经是自己的好友")
		}
	}

	now := time.Now()
	err = Repo.Save(&Friend{
		UserId:     req.SenderUUID,
		FriendId:   req.TargetUUID,
		Remarks:    req.Remarks,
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

	// 获取设备对应的TCP连接
	conn := connect.GetConn(req.TargetUUID)
	if conn == nil {
		// 消息接收者不在线
		return nil
	}

	conn.Send(pb.PackageType_PT_MESSAGE, nowMili, &message, nil)

	return nil
}
