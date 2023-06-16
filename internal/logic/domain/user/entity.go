package user

type User struct {
	ID           uint64 `gorm:"primary_key" json:"id"`
	PUuid        string `json:"p_uuid"`
	UUID         string `json:"uuid"`
	Email        string `json:"email"`
	Pwd          string `json:"-"`
	Created      int64  `json:"created"`
	Updated      int64  `json:"updated"`
	IdxEmailHash string `json:"idx_email_hash"` // 检索邮箱哈希
	Image        string `json:"image"`          // 头像
	Name         string `json:"name"`           // 昵称
	Desc         string `json:"desc"`           // 简介
	Source       string `json:"source"`         // 来源
	ArtJson      string `json:"art_json"`       // 艺术家json字段
	IsDel        int    `json:"is_del"`         // 0 正常 1 已注销
}

func (User) TableName() string {
	return "user"
}
