package repo

import (
	"gitee.com/starlink-world/astro-im/config"
	"gitee.com/starlink-world/astro-im/internal/logic/domain/message/model"
	"github.com/pkg/errors"
	"gorm.io/gorm"
)

const messageTableNum = 1

type messageRepo struct{}

var MessageRepo = new(messageRepo)

func (*messageRepo) tableName() string {
	return "message"
}

// Save 插入一条消息
func (d *messageRepo) Save(message model.Message) error {
	db := config.GlobalConf.MysqlConn
	sqlFunc := func(tx *gorm.DB) *gorm.DB {
		return tx.Table(d.tableName()).Create(&message)
	}
	if err := sqlFunc(db.Debug()).Error; err != nil {
		sqlStr := db.ToSQL(sqlFunc)
		return errors.Wrapf(config.ApiErrServer, "[提示]sql语句执行出错 sql内容：{ %s }\n[详情]%v\n", sqlStr, err)
	}
	return nil
}

//// ListBySeq 根据类型和id查询大于序号大于seq的消息
//func (d *messageRepo) ListBySeq(userId, seq, limit int64) ([]model.Message, bool, error) {
//	DB := db.DB.Table(d.tableName(userId)).
//		Where("user_id = ? and seq > ?", userId, seq)
//
//	var count int64
//	err := DB.Count(&count).Error
//	if err != nil {
//		return nil, false, gerrors.WrapError(err)
//	}
//	if count == 0 {
//		return nil, false, nil
//	}
//
//	var messages []model.Message
//	err = DB.Limit(limit).Find(&messages).Error
//	if err != nil {
//		return nil, false, gerrors.WrapError(err)
//	}
//	return messages, count > limit, nil
//}
