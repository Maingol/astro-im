package friend

import (
	"gitee.com/starlink-world/astro-im/config"
	"github.com/pkg/errors"

	"gorm.io/gorm"
)

type repo struct{}

var Repo = new(repo)

// Get 获取好友
func (*repo) Get(SenderUUID, TargetUUID string) (*Friend, error) {
	friend := Friend{}
	db := config.GlobalConf.MysqlConn
	sqlFunc := func(tx *gorm.DB) *gorm.DB {
		return tx.First(&friend, "user_id = ? and friend_id = ?", SenderUUID, TargetUUID)
	}
	err := sqlFunc(db).Error
	if err == gorm.ErrRecordNotFound {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		} else {
			sqlStr := db.ToSQL(sqlFunc)
			return nil, errors.Wrapf(config.ApiErrServer, "[提示]sql语句执行出错 sql内容：{ %s }\n[详情]%v\n", sqlStr, err)
		}
	}
	return &friend, nil
}

// Save 保存好友信息
func (*repo) Save(friend *Friend) error {
	db := config.GlobalConf.MysqlConn
	sqlFunc := func(tx *gorm.DB) *gorm.DB {
		return tx.Save(&friend)
	}
	if err := sqlFunc(db).Error; err != nil {
		sqlStr := db.ToSQL(sqlFunc)
		return errors.Wrapf(config.ApiErrServer, "[提示]sql语句执行出错 sql内容：{ %s }\n[详情]%v\n", sqlStr, err)
	}
	return nil
}
