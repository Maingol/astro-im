package repo

import (
	"gitee.com/starlink-world/astro-im/config"
	"gitee.com/starlink-world/astro-im/internal/logic/domain/group/entity"
	"gitee.com/starlink-world/astro-im/internal/logic/reqs"
	"gitee.com/starlink-world/astro-im/pkg/proto/pb"
	"github.com/pkg/errors"
	"gorm.io/gorm"
	"strings"
	"time"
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
			return nil, config.ApiErrGroupNotFound
		}
		sqlStr := db.ToSQL(sqlFunc)
		return nil, errors.Wrapf(config.ApiErrServer, "[提示]sql语句执行出错 sql内容：{ %s }\n[详情]%v\n", sqlStr, err)
	}

	return &group, nil
}

// Update 修改群组信息
func (*groupDao) Update(req reqs.UpdateGroupInfoReq) (*entity.Group, error) {
	if strings.TrimSpace(req.GName) == "" && strings.TrimSpace(req.GIntroduction) == "" {
		return nil, config.ApiErrUpdateGroupInfoEmpty
	}

	db := config.GlobalConf.MysqlConn

	// 检查群组是否存在
	var group entity.Group
	if err := db.Table("group").Where("g_uuid = ?", req.GUuid).Scan(&group).Error; err != nil {
		return nil, errors.Wrapf(config.ApiErrServer, "Error checking group existence: %v", err)
	}

	if group.Id == 0 {
		return nil, errors.Wrapf(config.ApiErrGroupNotFound, "Group with UUID %s not found", req.GUuid)
	}

	// 检查用户是否存在
	var userPkId int64
	if err := db.Table("user").Select("id").Where("uuid = ?", req.MUuid).Scan(&userPkId).Error; err != nil {
		return nil, errors.Wrapf(config.ApiErrServer, "Error checking member existence: %v", err)
	}

	if userPkId == 0 {
		return nil, errors.Wrapf(config.ApiErrUserNotFound, "Member with UUID %s not found", req.MUuid)
	}

	// 检查用户是否已经是群组成员
	var gu entity.GroupUser
	if err := db.Table("group_user").Where("g_uuid = ? AND user_id = ?", req.GUuid, req.MUuid).Scan(&gu).Error; err != nil {
		return nil, errors.Wrapf(config.ApiErrServer, "Error checking member group existence: %v", err)
	}

	if gu.Id == 0 {
		return nil, errors.Wrap(config.ApiErrNotGroupUser, "")
	}

	if strings.TrimSpace(req.GName) != "" {
		group.Name = req.GName
	}

	if strings.TrimSpace(req.GIntroduction) != "" {
		if gu.MemberType != int32(pb.MemberType_GMT_ADMIN) {
			return nil, config.ApiErrOnlyAdminOperate
		}
		group.Introduction = req.GIntroduction
	}

	group.Updated = time.Now().Unix()

	if err := db.Table("group").Save(&group).Error; err != nil {
		return nil, errors.Wrapf(config.ApiErrServer, "Error saving member group existence: %v", err)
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

func (*groupDao) Disband(req reqs.DisbandGroupReq) error {
	db := config.GlobalConf.MysqlConn

	// 检查群组是否存在
	var group entity.Group
	if err := db.Table("group").Where("g_uuid = ?", req.GUuid).Scan(&group).Error; err != nil {
		return errors.Wrapf(config.ApiErrServer, "Error checking group existence: %v", err)
	}

	if group.Id == 0 {
		return errors.Wrapf(config.ApiErrGroupNotFound, "Group with UUID %s not found", req.GUuid)
	}

	// 检查用户是否存在
	var userPkId int64
	if err := db.Table("user").Select("id").Where("uuid = ?", req.OUuid).Scan(&userPkId).Error; err != nil {
		return errors.Wrapf(config.ApiErrServer, "Error checking member existence: %v", err)
	}

	if userPkId == 0 {
		return errors.Wrapf(config.ApiErrUserNotFound, "Member with UUID %s not found", req.OUuid)
	}

	// 检查用户是否已经是群组成员
	var gu entity.GroupUser
	if err := db.Table("group_user").Where("g_uuid = ? AND user_id = ?", req.GUuid, req.OUuid).Scan(&gu).Error; err != nil {
		return errors.Wrapf(config.ApiErrServer, "Error checking member group existence: %v", err)
	}

	if gu.Id == 0 {
		return errors.Wrap(config.ApiErrNotGroupUser, "")
	}

	if gu.MemberType != int32(pb.MemberType_GMT_ADMIN) {
		return errors.Wrap(config.ApiErrOnlyAdminOperate, "")
	}

	if err := db.Table("group_user").Where("g_uuid = ?", req.GUuid).Scan(&group.Members).Error; err != nil {
		return errors.Wrapf(config.ApiErrServer, "Error select group members: %v", err)
	}

	tx := db.Begin()
	if err := tx.Exec("delete from group_user where g_uuid=?", req.GUuid).Error; err != nil {
		tx.Rollback()
		return errors.Wrapf(config.ApiErrServer, "Error delete from group_user: %v", err)
	}

	if err := tx.Exec("delete from message where to_uuid=?", req.GUuid).Error; err != nil {
		tx.Rollback()
		return errors.Wrapf(config.ApiErrServer, "Error delete from message: %v", err)
	}

	if err := tx.Delete(&group).Error; err != nil {
		tx.Rollback()
		return errors.Wrapf(config.ApiErrServer, "Error delete from group: %v", err)
	}

	tx.Commit()

	return nil
}

func (*groupDao) Leave(req reqs.LeaveGroupReq) error {
	db := config.GlobalConf.MysqlConn

	// 检查群组是否存在
	var group entity.Group
	if err := db.Table("group").Where("g_uuid = ?", req.GUuid).Scan(&group).Error; err != nil {
		return errors.Wrapf(config.ApiErrServer, "Error checking group existence: %v", err)
	}

	if group.Id == 0 {
		return errors.Wrapf(config.ApiErrGroupNotFound, "Group with UUID %s not found", req.GUuid)
	}

	// 检查用户是否存在
	var userPkId int64
	if err := db.Table("user").Select("id").Where("uuid = ?", req.LUuid).Scan(&userPkId).Error; err != nil {
		return errors.Wrapf(config.ApiErrServer, "Error checking member existence: %v", err)
	}

	if userPkId == 0 {
		return errors.Wrapf(config.ApiErrUserNotFound, "Member with UUID %s not found", req.LUuid)
	}

	// 检查用户是否已经是群组成员
	var gu entity.GroupUser
	if err := db.Table("group_user").Where("g_uuid = ? AND user_id = ?", req.GUuid, req.LUuid).Scan(&gu).Error; err != nil {
		return errors.Wrapf(config.ApiErrServer, "Error checking member group existence: %v", err)
	}

	if gu.Id == 0 {
		return errors.Wrap(config.ApiErrNotGroupUser, "")
	}

	tx := db.Begin()

	// 执行退群
	if err := tx.Delete(&gu).Error; err != nil {
		tx.Rollback()
		return errors.Wrapf(config.ApiErrServer, "Error delete group member: %v", err)
	}

	// 群主转让
	updateSql := `UPDATE group_user SET member_type = ? WHERE g_uuid = ? AND member_type = ? ORDER BY id ASC LIMIT 1`
	if gu.MemberType == int32(pb.MemberType_GMT_ADMIN) {
		if err := tx.Exec(updateSql, pb.MemberType_GMT_ADMIN, gu.GUuid, pb.MemberType_GMT_MEMBER).Error; err != nil {
			tx.Rollback()
			return errors.Wrapf(config.ApiErrServer, "Error reset group admin: %v", err)
		}
	}

	group.UserNum -= 1
	if err := tx.Save(&group).Error; err != nil {
		tx.Rollback()
		return errors.Wrapf(config.ApiErrServer, "Error update group member num: %v", err)
	}

	tx.Commit()
	return nil
}
