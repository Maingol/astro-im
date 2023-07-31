package repo

import (
	"gitee.com/starlink-world/astro-im/config"
	"gitee.com/starlink-world/astro-im/internal/logic/domain/group/entity"
	"gitee.com/starlink-world/astro-im/internal/logic/reqs"
	"github.com/pkg/errors"
	"gorm.io/gorm"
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
//// Get 获取群组用户信息,用户不存在返回nil
//func (*groupUserRepo) Get(groupId, userId int64) (*entity.GroupUser, error) {
//	var groupUser entity.GroupUser
//	err := db.DB.First(&groupUser, "group_id = ? and user_id = ?", groupId, userId).Error
//	if err != nil && err != gorm.ErrRecordNotFound {
//		return nil, gerrors.WrapError(err)
//	}
//	if err == gorm.ErrRecordNotFound {
//		return nil, nil
//	}
//	return &groupUser, nil
//}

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

func (d *groupUserRepo) AckGroupMsg(gUuid, userId string, msgId int64) error {
	db := config.GlobalConf.MysqlConn

	sqlFunc := func(tx *gorm.DB) *gorm.DB {
		return tx.Exec("update group_user set last_ack_msgid=? where g_uuid=? and user_id=?", msgId, gUuid, userId)
	}
	err := sqlFunc(db).Error
	if err != nil {
		sqlStr := db.ToSQL(sqlFunc)
		return errors.Wrapf(config.ApiErrServer, "[提示]sql语句执行出错 sql内容：{ %s }\n[详情]%v\n", sqlStr, err)
	}
	return nil
}
