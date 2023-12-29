package reqs

import "gitee.com/starlink-world/astro-im/pkg/proto/pb"

type GeneralRes struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data"`
}

type SendMessageReq struct {
	FromUuid     string `json:"from_uuid" binding:"required,uuid"`     //发送者uuid
	ReceiverUuid string `json:"receiver_uuid" binding:"required,uuid"` //接收者uuid
	Content      string `json:"content"`                               //消息内容
}

type SearchFriendReq struct {
	Email string `json:"email" binding:"required,email"` // 好友的邮箱地址
}

type SearchFriendRes struct {
	Uuid     string `json:"uuid"`
	Email    string `json:"email"`
	Name     string `json:"name"`
	Portrait string `json:"portrait"`
	UpdateDt int64  `json:"updateDt"`
}

type AddFriendReq struct {
	SenderUUID string `json:"sender_uuid" binding:"required,uuid"` // 好友请求发送者的uuid
	TargetUUID string `json:"target_uuid" binding:"required,uuid"` // 好友请求接收者的uuid
	Remarks    string `json:"remarks" binding:"lte=20"`            // 备注昵称
	Reason     string `json:"reason" binding:"lte=200"`            // 申请理由
}

type DeleteFriendReq struct {
	Uuid   string `json:"uuid" binding:"required,uuid"`   // 准备删除好友的用户
	Friend string `json:"friend" binding:"required,uuid"` // 被删除的好友
}

type BlockFriendReq struct {
	Uuid   string `json:"uuid" binding:"required,uuid"`   // 准备拉黑好友的用户
	Friend string `json:"friend" binding:"required,uuid"` // 被拉黑的好友
}

type GetBlackListReq struct {
	Uuid string `json:"uuid" binding:"required,uuid"`
}

type BlackListRemoveReq struct {
	Uuid   string `json:"uuid" binding:"required,uuid"`   // 准备移出拉黑好友的用户
	Friend string `json:"friend" binding:"required,uuid"` // 被拉黑的好友
}

type AcceptFriendApplyReq struct {
	SenderUUID string `json:"sender_uuid" binding:"required,uuid"` // 好友请求发送者的uuid
	TargetUUID string `json:"target_uuid" binding:"required,uuid"` // 好友请求接收者的uuid
	Remarks    string `json:"remarks"`                             // 备注昵称
}

type GetFriendListReq struct {
	UUID string `json:"uuid" binding:"required,uuid"`
}

type GetFriendListResOne struct {
	UUID      string `json:"uuid"`
	Email     string `json:"email"`
	Image     string `json:"image"`
	Name      string `json:"name"`
	Extra     string `json:"extra"`
	Remarks   string `json:"remarks"`
	Updated   int64  `json:"updated"`
	PublicKey string `json:"public_key"`
}

type GetFriendApplyListReq struct {
	UUID string `json:"uuid" binding:"required,uuid"`
}

type GetFriendApplyListResOne struct {
	Direction  int    `json:"direction"` // 0表示别人申请添加”我“为好友的记录，1表示”我“申请添加别人为好友的记录
	UUID       string `json:"uuid"`
	Email      string `json:"email"`
	Image      string `json:"image"`
	Name       string `json:"name"`
	Reason     string `json:"reason"`
	Status     int    `json:"status"`      // 0:待验证 1:好友申请被接受
	CreateTime int64  `json:"create_time"` // 好友申请发起的时间戳(秒级)
}

type GetMsgListReq struct {
	UUID      string `json:"uuid" binding:"required,uuid"`
	LastMsgId *int64 `json:"last_msg_id" binding:"required"` // 最后一条消息的唯一id
}

type GetOfflineMsgListReq struct {
	UUID string `json:"uuid" binding:"required,uuid"` // 需要拉取离线消息的用户
}

type GetOfflineMsgRes struct {
	MsgList []*pb.Message `json:"msg_list"`
	HasMore bool          `json:"has_more"`
}

type CreateGroupReq struct {
	OUuid        string   `json:"o_uuid" binding:"required,uuid"` // 群组创建者
	Members      []string `json:"members" binding:"required"`     // 群成员，数量必须大于2
	GroupName    string   `json:"group_name" binding:"required"`  // 群组名称
	Introduction string   `json:"introduction"`                   // 群简介
	Extra        string   `json:"extra"`                          // 附加字段
}

type DisbandGroupReq struct {
	OUuid string `json:"o_uuid" binding:"required,uuid"` // 群组创建者
	GUuid string `json:"g_uuid" binding:"required,uuid"` // 群组唯一uuid
}

type LeaveGroupReq struct {
	LUuid string `json:"l_uuid" binding:"required,uuid"` // 退群者uuid
	GUuid string `json:"g_uuid" binding:"required,uuid"` // 群组唯一uuid
}

type UploadSSReq struct {
	GUuid string            `json:"g_uuid" binding:"required,uuid"` // 群组唯一uuid
	Data  map[string]string `json:"data" binding:"required"`        // key:用户uuid,value:密文信息
}

type QuerySSReq struct {
	GUuid string `json:"g_uuid" binding:"required,uuid"` // 群组唯一uuid
	MUuid string `json:"m_uuid" binding:"required,uuid"` // 查询密文的用户uuid
}

type AddGroupMembersReq struct {
	GUuid   string   `json:"g_uuid" binding:"required,uuid"`  // 群组唯一uuid
	Inviter string   `json:"inviter" binding:"required,uuid"` // 邀请发起者
	Members []string `json:"members" binding:"required"`      // 待添加成员列表
}

type GenerateQRCodeReq struct {
	GUuid   string `json:"g_uuid" binding:"required,uuid"`  // 群组唯一uuid
	Inviter string `json:"inviter" binding:"required,uuid"` // 邀请发起者
	Size    int    `json:"size"`                            // 二维码图片大小
}

type DeleteGroupMemberReq struct {
	GUuid   string   `json:"g_uuid" binding:"required,uuid"` // 群组唯一uuid
	Admin   string   `json:"admin" binding:"required,uuid"`  // 群主uuid
	Members []string `json:"members" binding:"required"`     // 待删除群成员列表
}

type QueryGroupMembersReq struct {
	MUuid string `json:"m_uuid" binding:"required,uuid"` // 查询群组成员信息的用户uuid
	GUuid string `json:"g_uuid" binding:"required,uuid"` // 群组唯一uuid
}

type QueryGroupMembersRes struct {
	MemberId    string `json:"memberId"`    // 群组成员uuid
	Email       string `json:"email"`       // 成员邮箱地址
	DisplayName string `json:"displayName"` // 展示名称
	AvatarUrl   string `json:"avatarUrl"`   // 头像
	Type        int    `json:"type"`        // 成员类型 1：群管理员 2：普通成员
	UpdateDt    int64  `json:"updateDt"`    // 更新时间戳
}

type QueryGroupInfoReq struct {
	GUuid string `json:"g_uuid" binding:"required,uuid"` // 群组唯一uuid
	MUuid string `json:"m_uuid" binding:"required,uuid"` // 群成员
}

type UpdateGroupInfoReq struct {
	GUuid         string `json:"g_uuid" binding:"required,uuid"`    // 群组唯一uuid
	MUuid         string `json:"m_uuid" binding:"required,uuid"`    // 修改者
	GName         string `json:"g_name" binding:"lte=15"`           // 群名称
	GIntroduction string `json:"g_introduction" binding:"lte=2000"` // 群简介
}

type PullGroupsLastOfflineMsgReq struct {
	UUID string `json:"uuid" binding:"required,uuid"` // 需要拉取离线消息的用户
}

type PullGroupsLastOfflineMsgRes struct {
	GUuid     string      `json:"g_uuid"`
	LastMsg   *pb.Message `json:"last_msg"`
	UnreadNum int32       `json:"unread_num"`
}

type PullGroupsTotalOfflineMsgReq struct {
	GUuid   string `json:"g_uuid" binding:"required,uuid"` // 群uuid
	MUuid   string `json:"m_uuid" binding:"required,uuid"` // 用户uuid
	LastSeq int32  `json:"last_seq"`                       // 已拉取完成的最后一条seq
}

type PullGroupsPartOfflineMsgReq struct {
	GUuid   string `json:"g_uuid" binding:"required,uuid"` // 群uuid
	MUuid   string `json:"m_uuid" binding:"required,uuid"` // 用户uuid
	LastSeq int32  `json:"last_seq"`                       // 已拉取完成的最后一条seq
	MsgNum  int32  `json:"msg_num"`                        // 拉取消息的数量
}

type PullGroupsTotalOfflineMsgRes struct {
	MsgList []*pb.Message `json:"msg_list"`
	LastSeq int64         `json:"last_seq"`
	HasMore bool          `json:"has_more"`
}

type PullGroupsPartOfflineMsgRes struct {
	MsgList []*pb.Message `json:"msg_list"`
	NextSeq *int64        `json:"next_seq"`
	Count   int           `json:"count"`
	HasMore bool          `json:"has_more"`
}

type AckGroupMsgReq struct {
	GUuid  string `json:"g_uuid" binding:"required,uuid"`
	UserId string `json:"user_id" binding:"required,uuid"`
	Seq    int64  `json:"seq" binding:"required"`
}

type GetUserInfoReq struct {
	UUID string `json:"uuid" binding:"required,uuid"`
}

type ReportMessageReq struct {
	MessageID  int64  `json:"message_id"`
	UUID       string `json:"uuid" binding:"required,uuid"`
	TargetUUID string `json:"target_uuid"`
	Email      string `json:"email"  binding:"required"`
	Tag        int    `json:"tag"`
	Reason     string `json:"reason"  binding:"required"`
}
