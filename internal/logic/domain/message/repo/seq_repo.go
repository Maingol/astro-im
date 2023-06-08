package repo

import (
	"database/sql"
	"gitee.com/starlink-world/astro-im/config"
	"github.com/pkg/errors"
	"gorm.io/gorm"
)

const (
	SeqObjectTypeUser = 1 // 用户
	SeqObjectTypeRoom = 2 // 房间
)

type seqRepo struct{}

var SeqRepo = new(seqRepo)

// Incr 自增seq,并且获取自增后的值
func (*seqRepo) Incr(objectType int, objectId string) (int64, error) {
	tx := config.GlobalConf.MysqlConn.Begin()
	querySql := `select seq from seq where object_type = ? and object_id = ? for update`
	var seq int64
	var err error
	var sqlStr string

	sqlFunc := func(tx *gorm.DB) *gorm.DB {
		return tx.Raw(querySql, objectType, objectId)
	}

	err = sqlFunc(tx).Row().Scan(&seq)

	if err != nil {
		if err == sql.ErrNoRows { // 未查到目标记录
			querySql = "insert into seq (object_type,object_id,seq) values (?,?,?)"
			sqlFunc = func(tx *gorm.DB) *gorm.DB {
				return tx.Exec(querySql, objectType, objectId, seq+1)
			}
			if err = sqlFunc(tx).Error; err != nil {
				tx.Rollback()
				sqlStr = tx.ToSQL(sqlFunc)
				return 0, errors.Wrapf(config.ApiErrServer, "[提示]sql语句执行出错 sql内容：{ %s }\n[详情]%v\n", sqlStr, err)
			}
		} else { // 其他类型错误
			sqlStr = tx.ToSQL(sqlFunc)
			return 0, errors.Wrapf(config.ApiErrServer, "[提示]sql语句执行出错 sql内容：{ %s }\n[详情]%v\n", sqlStr, err)
		}
	} else { // 查到目标记录
		querySql = "update seq set seq = seq + 1 where object_type = ? and object_id = ?"
		sqlFunc = func(tx *gorm.DB) *gorm.DB {
			return tx.Exec(querySql, objectType, objectId)
		}
		if err = sqlFunc(tx).Error; err != nil {
			tx.Rollback()
			sqlStr = tx.ToSQL(sqlFunc)
			return 0, errors.Wrapf(config.ApiErrServer, "[提示]sql语句执行出错 sql内容：{ %s }\n[详情]%v\n", sqlStr, err)
		}
	}

	tx.Commit()

	return seq + 1, nil
}
