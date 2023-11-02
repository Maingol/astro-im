package entity

import (
	"gitee.com/starlink-world/astro-im/internal/logic/reqs"
	"gitee.com/starlink-world/astro-im/pkg/proto/pb"
	uuidpkg "github.com/google/uuid"
	"time"
)

const (
	UpdateTypeUpdate = 1
	UpdateTypeDelete = 2
	//DefaultGroupAvatar = "https://bafybeidqdamm4r6pqwebpfpzoedstp6rmlktfxoy3zfpegbksxod65dul4.ipfs.nftstorage.link/group_avatar.jpeg"
	DefaultGroupAvatar = "https://bafybeibt2uuvzwmebzdl35hcniocbkbv3h3va52b4s5o4iunsa64o6rgj4.ipfs.nftstorage.link/group_avatar.jpeg"
)

// Group 群组
type Group struct {
	Id                   int64       `json:"id"`                         // 群组id
	GUuid                string      `json:"g_uuid"`                     // 群组唯一uuid
	Name                 string      `json:"name"`                       // 组名
	AvatarUrl            string      `json:"avatar_url"`                 // 头像
	Introduction         string      `json:"introduction"`               // 群简介
	UserNum              int32       `json:"user_num"`                   // 群组人数
	Extra                string      `json:"extra"`                      // 附加字段
	AvisibleToNm         int32       `json:"avisible_to_nm"`             // 1：对群成员可见 2：对群成员不可见
	LastSeqBeforeVisible int32       `json:"last_seq_before_visible"`    // 群可见之前的最后一条消息的seq
	Created              int64       `json:"created"`                    // 创建时间
	Updated              int64       `json:"updated"`                    // 更新时间
	Members              []GroupUser `json:"members,omitempty" gorm:"-"` // 群组成员
}

type GroupWithMemberType struct {
	Group
	MemberType int32 `json:"member_type"`
}

func (Group) TableName() string {
	return "group"
}

type GroupUser struct {
	Id         int64  `json:"id"`           // 自增主键
	GUuid      string `json:"g_uuid"`       // 群组唯一uuid
	UserId     string `json:"user_id"`      // 用户id
	MemberType int32  `json:"member_type"`  // 群组类型
	Remarks    string `json:"remarks"`      // 备注
	Extra      string `json:"extra"`        // 附加属性
	Status     int    `json:"status"`       // 状态
	LastAckSeq int64  `json:"last_ack_seq"` // 最后一次确认的消息id
	Created    int64  `json:"created"`      // 创建时间
	Ss         string `json:"ss"`           // 密文
	PublicKey  string `json:"public_key"`   // 公钥
	Updated    int64  `json:"updated"`      // 更新时间
	UpdateType int    `gorm:"-"`            // 更新类型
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
		UserNum:      int32(len(req.Members) + 1),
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
		MemberType: int32(pb.MemberType_GMT_ADMIN),
		Created:    now,
		Updated:    now,
		UpdateType: UpdateTypeUpdate,
	})

	// 其他人添加为成员
	for i := range req.Members {
		group.Members = append(group.Members, GroupUser{
			GUuid:      group.GUuid,
			UserId:     req.Members[i],
			MemberType: int32(pb.MemberType_GMT_MEMBER),
			Created:    now,
			Updated:    now,
			UpdateType: UpdateTypeUpdate,
		})
	}
	return group
}
