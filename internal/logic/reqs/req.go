package reqs

type SendMessageToFriendReq struct {
	FromUuid     string `json:"from_uuid" binding:"required"`     //发送者uuid
	ReceiverUuid string `json:"receiver_uuid" binding:"required"` //接收者uuid
	Content      string `json:"content" binding:"required"`       //消息内容
}

type GeneralRes struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data"`
}
