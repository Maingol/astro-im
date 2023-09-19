package friend

import (
	"gitee.com/starlink-world/astro-im/config"
	"gitee.com/starlink-world/astro-im/internal/logic/domain/user"
	"gitee.com/starlink-world/astro-im/internal/logic/reqs"
	"github.com/pkg/errors"
	"sort"
	"time"

	"gorm.io/gorm"
)

type repo struct{}

var Repo = new(repo)

func (*repo) FriendNum(uuid string) (int32, error) {
	db := config.GlobalConf.MysqlConn
	querySql := "select count(1) from friend where user_id=? and (status=1 or status=2)"
	var num int32
	if err := db.Exec(querySql, uuid).Scan(&num).Error; err != nil {
		return 0, errors.Wrapf(config.ApiErrServer, "Error select friend num: %v", err)
	}
	return num, nil
}

// Get 获取好友
func (*repo) Get(SenderUUID, TargetUUID string) (*Friend, error) {
	friend := Friend{}
	db := config.GlobalConf.MysqlConn
	sqlFunc := func(tx *gorm.DB) *gorm.DB {
		return tx.First(&friend, "user_id = ? and friend_id = ?", SenderUUID, TargetUUID)
	}
	err := sqlFunc(db).Error
	if err != nil {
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

func (*repo) Delete(req reqs.DeleteFriendReq) error {
	db := config.GlobalConf.MysqlConn

	if err := db.Exec("delete from friend where ((user_id = ? AND friend_id = ?) or (user_id = ? AND friend_id = ?))", req.Uuid, req.Friend, req.Friend, req.Uuid).Error; err != nil {
		return errors.Wrapf(config.ApiErrServer, "Error delete friend: %v", err)
	}

	return nil
}

func (*repo) Block(req reqs.BlockFriendReq) error {
	db := config.GlobalConf.MysqlConn

	tx := db.Begin()
	// 先删掉发起好友申请和同意好友申请（status=2）的记录
	if err := tx.Exec("delete from friend where ((user_id = ? AND friend_id = ?) or (user_id = ? AND friend_id = ?))", req.Uuid, req.Friend, req.Friend, req.Uuid).Error; err != nil {
		tx.Rollback()
		return errors.Wrapf(config.ApiErrServer, "Error delete friend: %v", err)
	}

	friend := &Friend{
		UserId:     req.Uuid,
		FriendId:   req.Friend,
		Status:     FriendStatusBlock,
		CreateTime: time.Now(),
		UpdateTime: time.Now(),
	}
	if err := tx.Save(friend).Error; err != nil {
		tx.Rollback()
		return errors.Wrapf(config.ApiErrServer, "Error save: %v", err)
	}

	friend = &Friend{
		UserId:     req.Friend,
		FriendId:   req.Uuid,
		Status:     FriendStatusBlocked,
		CreateTime: time.Now(),
		UpdateTime: time.Now(),
	}
	if err := tx.Save(friend).Error; err != nil {
		return errors.Wrapf(config.ApiErrServer, "Error save: %v", err)
	}

	tx.Commit()

	return nil
}

func (*repo) BlackList(req reqs.GetBlackListReq) ([]user.BriefUser, error) {
	db := config.GlobalConf.MysqlConn

	querySql := `SELECT user.uuid,user.email,user.image,user.name
				 FROM friend JOIN user ON user.uuid=friend.friend_id
				 WHERE user_id=? AND status=?`

	var users []user.BriefUser
	if err := db.Raw(querySql, req.Uuid, FriendStatusBlock).Scan(&users).Error; err != nil {
		return nil, errors.Wrapf(config.ApiErrServer, "Error select: %v", err)
	}

	return users, nil
}

func (*repo) BlackListRemove(req reqs.BlackListRemoveReq) error {
	db := config.GlobalConf.MysqlConn

	querySql := `DELETE FROM friend WHERE (user_id=? or friend_id=?) AND (status=? or status=?)`
	if err := db.Exec(querySql, req.Uuid, req.Uuid, FriendStatusBlock, FriendStatusBlocked).Error; err != nil {
		return errors.Wrapf(config.ApiErrServer, "Error delete: %v", err)
	}

	return nil
}

// GetFriends 获取好友列表
func (*repo) GetFriends(uuid string) ([]*reqs.GetFriendListResOne, error) {
	db := config.GlobalConf.MysqlConn
	var friends []*reqs.GetFriendListResOne
	sqlFunc := func(tx *gorm.DB) *gorm.DB {
		return tx.Raw(`
			SELECT p.*
			FROM (
				SELECT t3.*, t4.public_key, t4.updated AS pub_updated
				FROM
					(SELECT name, email, "" AS extra, "" AS remarks, image, uuid, updated
					FROM user WHERE uuid = ?
					UNION ALL
					SELECT t2.name, t2.email, t1.extra, t1.remarks, t2.image, t2.uuid, t2.updated
					FROM friend AS t1
					JOIN user t2 ON t1.friend_id = t2.uuid
					WHERE t1.user_id = ? AND t2.is_del = 0 AND (t1.status = 1 OR t1.status = 2)
					) AS t3
				LEFT JOIN user_file_public_key t4 ON t3.uuid = t4.uuid
			) p
			INNER JOIN (
				SELECT uuid, MAX(pub_updated) AS max_pub_updated
				FROM (
					SELECT t3.uuid, t4.updated AS pub_updated
					FROM
						(SELECT name, email, "" AS extra, "" AS remarks, image, uuid, updated
						FROM user WHERE uuid = ?
						UNION ALL
						SELECT t2.name, t2.email, t1.extra, t1.remarks, t2.image, t2.uuid, t2.updated
						FROM friend AS t1
						JOIN user t2 ON t1.friend_id = t2.uuid
						WHERE t1.user_id = ? AND t2.is_del = 0 AND (t1.status = 1 OR t1.status = 2)
						) AS t3
					LEFT JOIN user_file_public_key t4 ON t3.uuid = t4.uuid
				) AS temp_result
				GROUP BY uuid
			) max_t
			ON p.uuid = max_t.uuid AND p.pub_updated = max_t.max_pub_updated;`, uuid, uuid, uuid, uuid).Scan(&friends)
	}
	err := sqlFunc(db).Error
	if err != nil {
		sqlStr := db.ToSQL(sqlFunc)
		return nil, errors.Wrapf(config.ApiErrServer, "[提示]sql语句执行出错 sql内容：{ %s }\n[详情]%v\n", sqlStr, err)
	}
	return friends, nil
}

// GetFriendsApply 获取好友申请列表
func (*repo) GetFriendsApply(uuid string) ([]*reqs.GetFriendApplyListResOne, error) {
	db := config.GlobalConf.MysqlConn
	var friends []*reqs.GetFriendApplyListResOne
	/*
		加上条件and (t1.status=0 or t1.status=1)，则表示只查好友申请记录，0是待验证，1是好友申请被接受
		direction为0表示别人申请添加”我“为好友的记录，应查询用户user_id的信息;direction为1表示”我“申请添加别人为好友的记录，应查询用户friend_id的信息
		别人申请添加”我“为好友的记录，在前端显示包括3种状态：接受、已过期、已添加
		”我“申请添加别人为好友的记录，在前端显示包括3种状态：待验证、已过期、已添加
	*/
	sqlFunc := func(tx *gorm.DB) *gorm.DB {
		return tx.Raw(`
			SELECT 0 as direction,t2.name,t2.email,t1.reason,t1.status,t2.image,t2.uuid,UNIX_TIMESTAMP(t1.create_time)*1000 as create_time
			FROM friend AS t1
			JOIN user t2 ON t1.user_id=t2.uuid
			WHERE t1.friend_id=? and t2.is_del=0 and (t1.status=0 or t1.status=1)
			UNION ALL
			SELECT 1 as direction,t2.name,t2.email,t1.reason,t1.status,t2.image,t2.uuid,UNIX_TIMESTAMP(t1.create_time)*1000 as create_time
			FROM friend AS t1
			JOIN user t2 ON t1.friend_id=t2.uuid
			WHERE t1.user_id=? and t2.is_del=0 and (t1.status=0 or t1.status=1)`, uuid, uuid).Scan(&friends)
	}
	err := sqlFunc(db).Error
	if err != nil {
		sqlStr := db.ToSQL(sqlFunc)
		return nil, errors.Wrapf(config.ApiErrServer, "[提示]sql语句执行出错 sql内容：{ %s }\n[详情]%v\n", sqlStr, err)
	}

	sort.Slice(friends, func(i, j int) bool {
		return friends[i].CreateTime < friends[j].CreateTime
	})

	return friends, nil
}

// IsFriend 判断好友关系
func (*repo) IsFriend(u1, u2 string) (bool, error) {
	db := config.GlobalConf.MysqlConn
	var friendRecord Friend
	if err := db.Table("friend").Where("status=2 and ((user_id = ? AND friend_id = ?) or (user_id = ? AND friend_id = ?))", u1, u2, u2, u1).Scan(&friendRecord).Error; err != nil {
		return false, errors.Wrapf(config.ApiErrServer, "Error query isfriend: %v", err)
	}

	return friendRecord.Id != 0, nil
}
