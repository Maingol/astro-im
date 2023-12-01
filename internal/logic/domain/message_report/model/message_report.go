package model

// MessageReport represents the structure for the message_report table in MySQL
type MessageReport struct {
	ID         uint64 `gorm:"primary_key" json:"id"`
	MessageID  int64  `gorm:"column:message_id" json:"message_id"`
	UUID       string `gorm:"column:uuid" json:"uuid"`
	TargetUUID string `gorm:"column:target_uuid" json:"target_uuid"`
	Email      string `gorm:"column:email" json:"email"`
	Tag        int    `gorm:"column:tag" json:"tag"`
	Reason     string `gorm:"column:reason" json:"reason"`
	State      int    `gorm:"column:state" json:"state"`
	CreateTime int64  `gorm:"column:create_time" json:"create_time"`
	UpdateTime int64  `gorm:"column:update_time" json:"update_time"`
}
