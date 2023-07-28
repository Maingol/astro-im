package repo

import (
	"gitee.com/starlink-world/astro-im/config"
	"gitee.com/starlink-world/astro-im/internal/logic/domain/group/entity"
	"github.com/pkg/errors"
	"gorm.io/gorm"
)

type groupDao struct{}

var GroupDao = new(groupDao)

// Get 获取群组信息
func (*groupDao) Get(gUuid string) (*entity.Group, error) {
	db := config.GlobalConf.MysqlConn
	var group = entity.Group{}

	sqlFunc := func(tx *gorm.DB) *gorm.DB {
		return tx.Where("g_uuid=?", gUuid).First(&group)
	}
	err := sqlFunc(db).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		sqlStr := db.ToSQL(sqlFunc)
		return nil, errors.Wrapf(config.ApiErrServer, "[提示]sql语句执行出错 sql内容：{ %s }\n[详情]%v\n", sqlStr, err)
	}

	return &group, nil
}

// Save 插入一条群组
func (*groupDao) Save(group *entity.Group) error {
	db := config.GlobalConf.MysqlConn

	sqlFunc := func(tx *gorm.DB) *gorm.DB {
		return tx.Save(&group)
	}
	err := sqlFunc(db).Error
	if err != nil {
		sqlStr := db.ToSQL(sqlFunc)
		return errors.Wrapf(config.ApiErrServer, "[提示]sql语句执行出错 sql内容：{ %s }\n[详情]%v\n", sqlStr, err)
	}

	return nil
}
