package user

import (
	"gitee.com/starlink-world/astro-im/config"
	"github.com/pkg/errors"

	"gorm.io/gorm"
)

type repo struct{}

var Repo = new(repo)

// Search 搜索好友
func (*repo) Search(email string) (*User, error) {
	user := User{}
	db := config.GlobalConf.MysqlConn
	sqlFunc := func(tx *gorm.DB) *gorm.DB {
		return tx.First(&user, "email = ?", email)
	}
	err := sqlFunc(db).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.Wrap(config.ApiErrUserNotFound, err.Error())
		} else {
			sqlStr := db.ToSQL(sqlFunc)
			return nil, errors.Wrapf(config.ApiErrServer, "[提示]sql语句执行出错 sql内容：{ %s }\n[详情]%v\n", sqlStr, err)
		}
	}
	return &user, nil
}

// GetUserInfoByUUID 根据uuid获取用户信息
func (*repo) GetUserInfoByUUID(uuid string) (*User, error) {
	user := User{}
	db := config.GlobalConf.MysqlConn
	sqlFunc := func(tx *gorm.DB) *gorm.DB {
		return tx.First(&user, "uuid = ? and is_del != 1", uuid)
	}
	err := sqlFunc(db).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.Wrap(config.ApiErrUserNotFound, err.Error())
		} else {
			sqlStr := db.ToSQL(sqlFunc)
			return nil, errors.Wrapf(config.ApiErrServer, "[提示]sql语句执行出错 sql内容：{ %s }\n[详情]%v\n", sqlStr, err)
		}
	}
	return &user, nil
}
