package repo

import (
	"encoding/json"
	"gitee.com/starlink-world/astro-im/config"
	"gitee.com/starlink-world/astro-im/internal/logic/domain/group/entity"
	"github.com/pkg/errors"
	"gorm.io/gorm"
)

type groupRepo struct{}

var GroupRepo = new(groupRepo)

//// Get 获取群组信息
//func (*groupRepo) Get(groupId int64) (*entity.Group, error) {
//	group, err := GroupCache.Get(groupId)
//	if err != nil {
//		return nil, err
//	}
//	if group != nil {
//		return group, nil
//	}
//
//	group, err = GroupDao.Get(groupId)
//	if err != nil {
//		return nil, err
//	}
//	members, err := GroupUserRepo.ListUser(groupId)
//	if err != nil {
//		return nil, err
//	}
//	group.Members = members
//
//	err = GroupCache.Set(group)
//	if err != nil {
//		return nil, err
//	}
//	return group, nil
//}

// Save 获取群组信息
func (*groupRepo) Save(group *entity.Group) error {
	err := GroupDao.Save(group)
	if err != nil {
		return err
	}

	members := group.Members
	for i := range members {
		if members[i].UpdateType == entity.UpdateTypeUpdate {
			err = GroupUserRepo.Save(&(members[i]))
			if err != nil {
				return err
			}
		}
		if members[i].UpdateType == entity.UpdateTypeDelete {
			err = GroupUserRepo.Delete(group.GUuid, members[i].UserId)
			if err != nil {
				return err
			}
		}
	}

	return nil
}

// Get 获取群组信息
func (*groupRepo) Get(gUuid string) (*entity.Group, error) {
	return GroupDao.Get(gUuid)
}

func (d *groupRepo) NeedNoticeInvitedToGroup(gUuid string) (bool, error) {
	db := config.GlobalConf.MysqlConn

	var extra string
	sqlFunc := func(tx *gorm.DB) *gorm.DB {
		return tx.Raw("select extra from `group` where g_uuid=?", gUuid).Scan(&extra)
	}
	if err := sqlFunc(db).Error; err != nil {
		sqlStr := db.ToSQL(sqlFunc)
		return false, errors.Wrapf(config.ApiErrServer, "[提示]sql语句执行出错 sql内容：{ %s }\n[详情]%v\n", sqlStr, err)
	}

	if extra == "" {
		return true, nil
	}

	var m map[string]interface{}
	if err := json.Unmarshal([]byte(extra), &m); err != nil {
		return false, errors.Wrapf(config.ApiErrServer, "[提示]json.Unmarshal err \n[详情]%v\n", err)
	}

	if val, ok := m["invited_to_group_noticed"]; ok {
		if ok && val.(bool) == true {
			return false, nil
		}
	}

	return false, nil
}

func (d *groupRepo) FinishNoticeInvitedToGroup(gUuid string) error {
	m := map[string]interface{}{"invited_to_group_noticed": true}
	extra, err := json.Marshal(m)
	if err != nil {
		return errors.Wrapf(config.ApiErrServer, "[提示]json.marshal err \n[详情]%v\n", err)
	}

	db := config.GlobalConf.MysqlConn

	sqlFunc := func(tx *gorm.DB) *gorm.DB {
		return tx.Raw("update `group` set extra = ? where g_uuid=?", string(extra), gUuid).Scan(&extra)
	}
	if err := sqlFunc(db).Error; err != nil {
		sqlStr := db.ToSQL(sqlFunc)
		return errors.Wrapf(config.ApiErrServer, "[提示]sql语句执行出错 sql内容：{ %s }\n[详情]%v\n", sqlStr, err)
	}

	return nil
}
