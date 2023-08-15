package repo

import (
	"encoding/json"
	"gitee.com/starlink-world/astro-im/config"
	"gitee.com/starlink-world/astro-im/internal/logic/domain/group/entity"
	"gitee.com/starlink-world/astro-im/internal/logic/reqs"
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

// Update 更新群组信息
func (*groupRepo) Update(req reqs.UpdateGroupInfoReq) (*entity.Group, error) {
	return GroupDao.Update(req)
}

func (*groupRepo) Disband(req reqs.DisbandGroupReq) error {
	return GroupDao.Disband(req)
}

func (*groupRepo) Leave(req reqs.LeaveGroupReq) error {
	return GroupDao.Leave(req)
}

func (d *groupRepo) IsGroupVisible(gUuid string) (bool, error) {
	db := config.GlobalConf.MysqlConn

	var avisible int32
	sqlFunc := func(tx *gorm.DB) *gorm.DB {
		return tx.Raw("select avisible_to_nm from `group` where g_uuid=?", gUuid).Scan(&avisible)
	}
	if err := sqlFunc(db).Error; err != nil {
		sqlStr := db.ToSQL(sqlFunc)
		return false, errors.Wrapf(config.ApiErrServer, "[提示]sql语句执行出错 sql内容：{ %s }\n[详情]%v\n", sqlStr, err)
	}

	if avisible == 1 {
		return true, nil
	}

	return false, nil
}

func (d *groupRepo) SetGroupAvisible(gUuid string) error {
	db := config.GlobalConf.MysqlConn

	sqlFunc := func(tx *gorm.DB) *gorm.DB {
		return tx.Exec("update `group` set avisible_to_nm=1 where g_uuid=?", gUuid)
	}
	if err := sqlFunc(db).Error; err != nil {
		sqlStr := db.ToSQL(sqlFunc)
		return errors.Wrapf(config.ApiErrServer, "[提示]sql语句执行出错 sql内容：{ %s }\n[详情]%v\n", sqlStr, err)
	}

	return nil
}

func (d *groupRepo) SetLastSeqBeforeVisible(gUuid string) error {
	db := config.GlobalConf.MysqlConn

	sqlFunc := func(tx *gorm.DB) *gorm.DB {
		return tx.Exec("update `group` set last_seq_before_visible=(select max(seq) from  message WHERE to_uuid=?) WHERE g_uuid=?", gUuid, gUuid)
	}
	if err := sqlFunc(db).Error; err != nil {
		sqlStr := db.ToSQL(sqlFunc)
		return errors.Wrapf(config.ApiErrServer, "[提示]sql语句执行出错 sql内容：{ %s }\n[详情]%v\n", sqlStr, err)
	}

	return nil
}

func (d *groupRepo) GetLastSeqBeforeVisible(gUuid string) (int32, error) {
	db := config.GlobalConf.MysqlConn

	var lastSeq int32
	sqlFunc := func(tx *gorm.DB) *gorm.DB {
		return tx.Raw("select last_seq_before_visible from `group` where g_uuid=?", gUuid).Scan(&lastSeq)
	}
	if err := sqlFunc(db).Error; err != nil {
		sqlStr := db.ToSQL(sqlFunc)
		return 0, errors.Wrapf(config.ApiErrServer, "[提示]sql语句执行出错 sql内容：{ %s }\n[详情]%v\n", sqlStr, err)
	}

	return lastSeq, nil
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
