package model

import (
	//"gim/pkg/protocol/pb"
	//"gim/pkg/util"
	"time"
)

// Message 消息
type Message struct {
	Id        int64     // 自增主键
	MessageId int64     // 唯一id
	FromUuid  string    // 发送者uuid
	ToUuid    string    // 接收者uuid
	RequestId int64     // 请求id
	Code      int32     // 推送码
	Content   []byte    // 推送内容
	Seq       int64     // 消息同步序列
	SendTime  time.Time // 消息发送时间
	Status    int32     // 创建时间
}

type GroupNoticeMsgRule struct {
	Text      string              `json:"text"`
	Rule      map[string][]string `json:"rule"`
	WhiteUuid string              `json:"white_uuid"` // 只给谁看
	BlackUuid string              `json:"black_uuid"` // 谁不可以看
}

const (
	ConversationTypeSingle     = 0
	ConversationTypeGroup      = 1
	ContentTypeTipNotification = 90
)

// ProtoMessage 这个结构体序列化后，再转换成[]byte类型，就是message表中content的内容
type ProtoMessage struct {
	ConversationType int                 `json:"conversationType"`
	Direction        int                 `json:"direction"`
	From             string              `json:"from"`
	Line             int                 `json:"line"`
	MessageID        int64               `json:"messageId"`
	Status           int                 `json:"status"`
	Target           string              `json:"target"`
	Timestamp        int64               `json:"timestamp"`
	Content          ProtoMessageContent `json:"content"`
}

type ProtoMessageContent struct {
	Type              int      `json:"type"`
	Content           string   `json:"content"`
	SearchableContent string   `json:"searchableContent"`
	PushContent       string   `json:"pushContent"`
	BinaryContent     string   `json:"binaryContent"`
	LocalContent      string   `json:"localContent"`
	MediaType         int      `json:"mediaType"`
	RemoteMediaUrl    string   `json:"remoteMediaUrl"`
	LocalMediaPath    string   `json:"localMediaPath"`
	MentionedType     int      `json:"mentionedType"`
	MentionedTargets  []string `json:"mentionedTargets"`
}
