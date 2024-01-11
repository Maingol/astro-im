package repo

import (
	"gitee.com/starlink-world/astro-im/config"
	"gitee.com/starlink-world/astro-im/internal/logic/domain/group/entity"
	"gitee.com/starlink-world/astro-im/internal/logic/reqs"
	"gitee.com/starlink-world/astro-im/pkg/proto/pb"
	"github.com/pkg/errors"
	"gorm.io/gorm"
	"time"
)

type groupUserRepo struct{}

var GroupUserRepo = new(groupUserRepo)

//// ListByUserId 获取用户加入的群组信息
//func (*groupUserRepo) ListByUserId(userId int64) ([]entity.Group, error) {
//	var groups []entity.Group
//	err := db.DB.Select("g.id,g.name,g.avatar_url,g.introduction,g.user_num,g.extra,g.create_time,g.update_time").
//		Table("group_user u").
//		Joins("join `group` g on u.group_id = g.id").
//		Where("u.user_id = ?", userId).
//		Find(&groups).Error
//	if err != nil {
//		return nil, gerrors.WrapError(err)
//	}
//	return groups, nil
//}
//
//// ListUser 获取群组用户信息
//func (*groupUserRepo) ListUser(groupId int64) ([]entity.GroupUser, error) {
//	var groupUsers []entity.GroupUser
//	err := db.DB.Find(&groupUsers, "group_id = ?", groupId).Error
//	if err != nil {
//		return nil, gerrors.WrapError(err)
//	}
//	return groupUsers, nil
//}
//

// Get 获取群组用户信息,用户不存在返回nil
func (*groupUserRepo) Get(groupId, userId string) (*entity.GroupUser, error) {
	db := config.GlobalConf.MysqlConn
	var groupUser entity.GroupUser
	err := db.First(&groupUser, "g_uuid = ? and user_id = ?", groupId, userId).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, errors.Wrapf(config.ApiErrServer, "Error get member group existence: %v", err)
	}
	if err == gorm.ErrRecordNotFound {
		return &entity.GroupUser{}, nil
	}
	return &groupUser, nil
}

func (*groupUserRepo) QueryMembersUuid(gUuid string) ([]string, error) {
	db := config.GlobalConf.MysqlConn
	var membersUuid []string

	sqlFunc := func(tx *gorm.DB) *gorm.DB {
		return tx.Raw("select user_id from group_user where g_uuid=?", gUuid).Scan(&membersUuid)
	}
	if err := sqlFunc(db).Error; err != nil {
		sqlStr := db.ToSQL(sqlFunc)
		return nil, errors.Wrapf(config.ApiErrServer, "[提示]sql语句执行出错 sql内容：{ %s }\n[详情]%v\n", sqlStr, err)
	}

	return membersUuid, nil
}

func (*groupUserRepo) QueryMembers(req reqs.QueryGroupMembersReq) ([]reqs.QueryGroupMembersRes, error) {
	db := config.GlobalConf.MysqlConn
	querySql := `
		SELECT t1.user_id,t2.remarks,t3.name,t3.email,t3.image,t1.member_type,t1.updated
		FROM group_user t1
		LEFT JOIN friend t2 ON t2.friend_id = t1.user_id AND t2.user_id = ?
		JOIN user t3 on t3.uuid=t1.user_id
		WHERE g_uuid = ?`

	sqlFunc := func(tx *gorm.DB) *gorm.DB {
		return tx.Raw(querySql, req.MUuid, req.GUuid)
	}
	rows, err := sqlFunc(db).Rows()
	if err != nil {
		sqlStr := db.ToSQL(sqlFunc)
		return nil, errors.Wrapf(config.ApiErrServer, "[提示]sql语句执行出错 sql内容：{ %s }\n[详情]%v\n", sqlStr, err)
	}

	members := make([]reqs.QueryGroupMembersRes, 0)
	members = append(members, reqs.QueryGroupMembersRes{})
	for rows.Next() {
		var userId, name, email, image string
		var remarks *string
		var memberType int
		var updated int64
		rows.Scan(&userId, &remarks, &name, &email, &image, &memberType, &updated)

		displayName := email
		if name != "" {
			displayName = name
		}
		if remarks != nil && *remarks != "" {
			displayName = *remarks
		}

		member := reqs.QueryGroupMembersRes{
			MemberId:    userId,
			Email:       email,
			DisplayName: displayName,
			AvatarUrl:   image,
			Type:        memberType,
			UpdateDt:    updated,
		}

		if memberType == 1 {
			members[0] = member
		} else {
			members = append(members, member)
		}
	}

	return members, nil
}

func (*groupUserRepo) AddGroupMembers(req reqs.AddGroupMembersReq) error {
	db := config.GlobalConf.MysqlConn

	// 检查群组是否存在
	var group entity.Group
	if err := db.Table("group").Where("g_uuid = ?", req.GUuid).Scan(&group).Error; err != nil {
		return errors.Wrapf(config.ApiErrServer, "Error checking group existence: %v", err)
	}

	if group.Id == 0 {
		return errors.Wrapf(config.ApiErrGroupNotFound, "Group with UUID %s not found", req.GUuid)
	}

	tx := db.Begin()

	now := time.Now().Unix()
	updateSql := `update group_user set last_ack_seq=(select max(seq) from  message WHERE to_uuid=?)
				WHERE g_uuid=? and user_id=?`
	for _, memberID := range req.Members {
		// 检查用户是否存在
		var userPkId int64
		if err := tx.Table("user").Select("id").Where("uuid = ?", memberID).Scan(&userPkId).Error; err != nil {
			tx.Rollback()
			return errors.Wrapf(config.ApiErrServer, "Error checking member existence: %v", err)
		}

		if userPkId == 0 {
			return errors.Wrapf(config.ApiErrUserNotFound, "Member with UUID %s not found", memberID)
		}

		// 检查用户是否已经是群组成员
		var guPkId int64
		if err := tx.Table("group_user").Select("id").Where("g_uuid = ? AND user_id = ?", req.GUuid, memberID).Scan(&guPkId).Error; err != nil {
			tx.Rollback()
			return errors.Wrapf(config.ApiErrServer, "Error checking member group existence: %v", err)
		}

		if guPkId > 0 {
			continue
		}

		groupMember := entity.GroupUser{
			GUuid:      req.GUuid,
			UserId:     memberID,
			MemberType: int32(pb.MemberType_GMT_MEMBER), // Assuming members are added as regular members
			Created:    now,
			Updated:    now,
		}

		if err := tx.Create(&groupMember).Error; err != nil {
			tx.Rollback()
			return errors.Wrapf(config.ApiErrServer, "Error inserting member into group_user table: %v", err)
		}

		// 禁止新成员查看群内历史消息
		if err := tx.Exec(updateSql, req.GUuid, req.GUuid, memberID).Error; err != nil {
			tx.Rollback()
			return errors.Wrapf(config.ApiErrServer, "Error update new member's last_ack_seq: %v", err)
		}
	}

	group.UserNum += int32(len(req.Members))
	if err := tx.Save(group).Error; err != nil {
		tx.Rollback()
		return errors.Wrapf(config.ApiErrServer, "Error update group UserNum: %v", err)
	}

	tx.Commit()

	config.GlobalConf.AvatarTaskChan <- req.GUuid

	return nil
}

func (*groupUserRepo) DeleteGroupMember(req reqs.DeleteGroupMemberReq) (*entity.Group, error) {
	db := config.GlobalConf.MysqlConn

	var gu entity.GroupUser
	if err := db.Table("group_user").Where("user_id = ? and g_uuid=?", req.Admin, req.GUuid).Scan(&gu).Error; err != nil {
		return nil, errors.Wrapf(config.ApiErrServer, "Error checking member group existence: %v", err)
	}

	if gu.Id == 0 {
		return nil, errors.Wrap(config.ApiErrAdminNotGroupUser, "")
	}

	if gu.MemberType != int32(pb.MemberType_GMT_ADMIN) {
		return nil, errors.Wrap(config.ApiErrOnlyAdminOperate, "")
	}

	// 检查群组是否存在
	var group entity.Group
	if err := db.Table("group").Where("g_uuid = ?", gu.GUuid).Scan(&group).Error; err != nil {
		return nil, errors.Wrapf(config.ApiErrServer, "Error checking group existence: %v", err)
	}

	if group.Id == 0 {
		return nil, errors.Wrap(config.ApiErrGroupNotFound, "")
	}

	tx := db.Begin()
	for _, member := range req.Members {
		var guDelete entity.GroupUser
		if err := tx.Table("group_user").Where("g_uuid = ? and user_id = ?", gu.GUuid, member).Scan(&guDelete).Error; err != nil {
			tx.Rollback()
			return nil, errors.Wrapf(config.ApiErrServer, "Error checking member group existence: %v", err)
		}

		if guDelete.Id == 0 {
			return nil, errors.Wrap(config.ApiErrDeleteMemberNotGroupUser, "")
		}

		if err := tx.Delete(&guDelete).Error; err != nil {
			tx.Rollback()
			return nil, errors.Wrapf(config.ApiErrServer, "Error delete member group existence: %v", err)
		}
	}

	group.UserNum -= int32(len(req.Members))
	if err := tx.Save(group).Error; err != nil {
		tx.Rollback()
		return nil, errors.Wrapf(config.ApiErrServer, "Error update group UserNum: %v", err)
	}

	tx.Commit()

	return &group, nil
}

// Save 将用户添加到群组
func (*groupUserRepo) Save(groupUser *entity.GroupUser) error {
	db := config.GlobalConf.MysqlConn

	sqlFunc := func(tx *gorm.DB) *gorm.DB {
		return tx.Save(&groupUser)
	}
	err := sqlFunc(db).Error
	if err != nil {
		sqlStr := db.ToSQL(sqlFunc)
		return errors.Wrapf(config.ApiErrServer, "[提示]sql语句执行出错 sql内容：{ %s }\n[详情]%v\n", sqlStr, err)
	}

	return nil
}

// Delete 将用户从群组删除
func (d *groupUserRepo) Delete(gUuid, userId string) error {
	db := config.GlobalConf.MysqlConn

	groupUser := entity.GroupUser{
		GUuid:  gUuid,
		UserId: userId,
	}

	sqlFunc := func(tx *gorm.DB) *gorm.DB {
		return tx.Delete(&groupUser)
	}
	err := sqlFunc(db).Error
	if err != nil {
		sqlStr := db.ToSQL(sqlFunc)
		return errors.Wrapf(config.ApiErrServer, "[提示]sql语句执行出错 sql内容：{ %s }\n[详情]%v\n", sqlStr, err)
	}

	return nil
}

func (d *groupUserRepo) AckGroupMsg(gUuid, userId string, seq int64) error {
	db := config.GlobalConf.MysqlConn

	sqlFunc := func(tx *gorm.DB) *gorm.DB {
		return tx.Exec("update group_user set last_ack_seq=? where g_uuid=? and user_id=?", seq, gUuid, userId)
	}
	err := sqlFunc(db).Error
	if err != nil {
		sqlStr := db.ToSQL(sqlFunc)
		return errors.Wrapf(config.ApiErrServer, "[提示]sql语句执行出错 sql内容：{ %s }\n[详情]%v\n", sqlStr, err)
	}
	return nil
}

func (d *groupUserRepo) GetGroupOwner(gUuid string) (string, error) {
	db := config.GlobalConf.MysqlConn

	var oUuid string
	sqlFunc := func(tx *gorm.DB) *gorm.DB {
		return tx.Raw("select user_id from group_user where g_uuid=? and member_type=? limit 1", gUuid, pb.MemberType_GMT_ADMIN).Scan(&oUuid)
	}
	err := sqlFunc(db).Error
	if err != nil {
		sqlStr := db.ToSQL(sqlFunc)
		return "", errors.Wrapf(config.ApiErrServer, "[提示]sql语句执行出错 sql内容：{ %s }\n[详情]%v\n", sqlStr, err)
	}

	return oUuid, nil
}

func (d *groupUserRepo) UploadSS(req reqs.UploadSSReq) error {
	db := config.GlobalConf.MysqlConn

	updateSql := `UPDATE group_user SET ss = ?,public_key = COALESCE(
					(SELECT public_key
					FROM user_file_public_key
					WHERE uuid = ? and source="app"
					ORDER BY created DESC
					LIMIT 1), '') 
				  WHERE g_uuid = ? AND user_id = ?`
	for uuid, ss := range req.Data {
		if err := db.Exec(updateSql, ss, uuid, req.GUuid, uuid).Error; err != nil {
			return errors.Wrapf(config.ApiErrServer, "Error update group_user: %v", err)
		}
	}

	return nil
}

func (d *groupUserRepo) QuerySS(req reqs.QuerySSReq) (*entity.GroupUser, error) {
	db := config.GlobalConf.MysqlConn

	var gu entity.GroupUser
	querySql := "select ss,public_key from group_user where g_uuid=? and user_id=?"
	if err := db.Raw(querySql, req.GUuid, req.MUuid).Scan(&gu).Error; err != nil {
		return nil, errors.Wrapf(config.ApiErrServer, "Error query group_user: %v", err)
	}

	return &gu, nil
}
