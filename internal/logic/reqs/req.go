package reqs

type GeneralRes struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data"`
}

type SendMessageToFriendReq struct {
	FromUuid     string `json:"from_uuid" binding:"required,uuid"`     //发送者uuid
	ReceiverUuid string `json:"receiver_uuid" binding:"required,uuid"` //接收者uuid
	Content      string `json:"content" binding:"required"`            //消息内容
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
	Remarks    string `json:"remarks"`                             // 备注昵称
	Reason     string `json:"reason"`                              // 申请理由
}

type AcceptFriendApplyReq struct {
	SenderUUID string `json:"sender_uuid" binding:"required,uuid"` // 好友请求发送者的uuid
	TargetUUID string `json:"target_uuid" binding:"required,uuid"` // 好友请求接收者的uuid
	Remarks    string `json:"remarks"`                             // 备注昵称
}

type GetFriendListReq struct {
	UUID string `json:"uuid" binding:"required,uuid"`
}
