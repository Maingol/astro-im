package entity

import (
	"gitee.com/starlink-world/astro-im/internal/logic/reqs"
	"gitee.com/starlink-world/astro-im/pkg/proto/pb"
	uuidpkg "github.com/google/uuid"
	"time"
)

const (
	UpdateTypeUpdate   = 1
	UpdateTypeDelete   = 2
	DefaultGroupAvatar = "https://bafybeidqdamm4r6pqwebpfpzoedstp6rmlktfxoy3zfpegbksxod65dul4.ipfs.nftstorage.link/group_avatar.jpeg"
)

// Group 群组
type Group struct {
	Id           int64       // 群组id
	GUuid        string      // 群组唯一uuid
	Name         string      // 组名
	AvatarUrl    string      // 头像
	Introduction string      // 群简介
	UserNum      int32       // 群组人数
	Extra        string      // 附加字段
	Created      int64       // 创建时间
	Updated      int64       // 更新时间
	Members      []GroupUser `gorm:"-"` // 群组成员
}

func (Group) TableName() string {
	return "group"
}

type GroupUser struct {
	Id           int64  // 自增主键
	GUuid        string // 群组唯一uuid
	UserId       string // 用户id
	MemberType   int    // 群组类型
	Remarks      string // 备注
	Extra        string // 附加属性
	Status       int    // 状态
	LastAckMsgid int64  // 最后一次确认的消息id
	Created      int64  // 创建时间
	Updated      int64  // 更新时间
	UpdateType   int    `gorm:"-"` // 更新类型
}

func (GroupUser) TableName() string {
	return "group_user"
}

func CreateGroup(req reqs.CreateGroupReq) *Group {
	now := time.Now().Unix()
	group := &Group{
		GUuid:        uuidpkg.New().String(),
		Name:         req.GroupName,
		Introduction: req.Introduction,
		Extra:        req.Extra,
		Members:      make([]GroupUser, 0, len(req.Members)+1),
		AvatarUrl:    DefaultGroupAvatar,
		Created:      now,
		Updated:      now,
	}

	// 创建者添加为管理员
	group.Members = append(group.Members, GroupUser{
		GUuid:      group.GUuid,
		UserId:     req.OUuid,
		MemberType: int(pb.MemberType_GMT_ADMIN),
		Created:    now,
		Updated:    now,
		UpdateType: UpdateTypeUpdate,
	})

	// 其他人添加为成员
	for i := range req.Members {
		group.Members = append(group.Members, GroupUser{
			GUuid:      group.GUuid,
			UserId:     req.Members[i],
			MemberType: int(pb.MemberType_GMT_MEMBER),
			Created:    now,
			Updated:    now,
			UpdateType: UpdateTypeUpdate,
		})
	}
	return group
}
