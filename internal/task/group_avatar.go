package task

import (
	"gitee.com/starlink-world/astro-im/config"
	"gitee.com/starlink-world/astro-im/internal/logic/domain/group/entity"
	"gitee.com/starlink-world/astro-im/internal/logic/domain/message/service"
	"gitee.com/starlink-world/astro-im/internal/logic/reqs"
	"gitee.com/starlink-world/astro-im/pkg/file"
	"gitee.com/starlink-world/astro-im/pkg/logger"
	"github.com/pkg/errors"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func RunTaskMakeGroupAvatar() {
	db := config.GlobalConf.MysqlConn

	querySql := `select t2.image 
			from group_user t1
			left join user t2 on t1.user_id=t2.uuid
			WHERE g_uuid=?
			and t2.image is not NULL and t2.image!=""
			order by t1.id`

	updateSql := "update `group` set avatar_url=? where g_uuid=?"

	for gUuid := range config.GlobalConf.AvatarTaskChan {
		var memberAvatars []string
		sqlFunc := func(tx *gorm.DB) *gorm.DB {
			return tx.Raw(querySql, gUuid).Scan(&memberAvatars)
		}
		if err := sqlFunc(db).Error; err != nil {
			sqlStr := db.ToSQL(sqlFunc)
			newErr := errors.Wrapf(err, "[提示]sql语句执行出错 sql内容：{ %s }\n", sqlStr)
			logger.Error("[RunTaskMakeGroupAvatar] run query sql err", zap.Error(newErr))
			continue
		}

		if len(memberAvatars) == 0 {
			continue
		}

		if len(memberAvatars) <= 9 {
			groupAvatar, err := file.MakeGroupAvatar(memberAvatars)
			if err != nil {
				logger.Error("[RunTaskMakeGroupAvatar] file.MakeGroupAvatar err", zap.Error(err))
				continue
			}

			sqlFunc = func(tx *gorm.DB) *gorm.DB {
				return tx.Exec(updateSql, groupAvatar, gUuid)
			}
			if err = sqlFunc(db).Error; err != nil {
				sqlStr := db.ToSQL(sqlFunc)
				newErr := errors.Wrapf(err, "[提示]sql语句执行出错 sql内容：{ %s }\n", sqlStr)
				logger.Error("[RunTaskMakeGroupAvatar] run update sql err", zap.Error(newErr))
				continue
			}
		}

		var group entity.Group
		if err := db.Table("group").Where("g_uuid = ?", gUuid).Scan(&group).Error; err != nil {
			logger.Error("[RunTaskMakeGroupAvatar] Error query group info:", zap.Error(err))
			return
		}

		if group.Id != 0 {
			if err := service.SendGroupInfoUpdatedNoticeMsg(reqs.SendMessageReq{
				FromUuid:     gUuid,
				ReceiverUuid: gUuid,
			}, group); err != nil {
				logger.Error("[RunTaskMakeGroupAvatar] SendGroupInfoUpdatedNoticeMsg err", zap.Error(err))
			}
		}
	}
}
