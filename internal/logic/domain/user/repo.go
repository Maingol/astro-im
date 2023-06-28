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
		return tx.First(&user, "uuid = ?", uuid)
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

// GetFriends 获取好友列表
func (*repo) GetFriends(uuid string) ([]*MoreInfoUser, error) {
	db := config.GlobalConf.MysqlConn
	var friends []*MoreInfoUser
	sqlFunc := func(tx *gorm.DB) *gorm.DB {
		return tx.Raw(`
			SELECT name,email,"" as extra,"" as remarks,image,uuid,updated
			FROM user WHERE uuid=?
			UNION ALL
			SELECT t2.name,t2.email,t1.extra,t1.remarks,t2.image,t2.uuid,t2.updated
			FROM friend AS t1
			JOIN user t2 ON t1.friend_id=t2.uuid
			WHERE t1.user_id=? and t2.is_del=0`, uuid, uuid).Scan(&friends)
	}
	err := sqlFunc(db).Error
	if err != nil {
		sqlStr := db.ToSQL(sqlFunc)
		return nil, errors.Wrapf(config.ApiErrServer, "[提示]sql语句执行出错 sql内容：{ %s }\n[详情]%v\n", sqlStr, err)
	}
	return friends, nil
}
