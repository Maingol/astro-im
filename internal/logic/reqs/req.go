package reqs

type GeneralRes struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data"`
}

type SendMessageToFriendReq struct {
	FromUuid     string `json:"from_uuid" binding:"required"`     //发送者uuid
	ReceiverUuid string `json:"receiver_uuid" binding:"required"` //接收者uuid
	Content      string `json:"content" binding:"required"`       //消息内容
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
