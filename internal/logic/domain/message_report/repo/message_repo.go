package repo

import (
	"gitee.com/starlink-world/astro-im/config"
	"gitee.com/starlink-world/astro-im/internal/logic/domain/message_report/model"
	"github.com/pkg/errors"
	"gorm.io/gorm"
)

type messageReportRepo struct{}

var MessageReportRepo = new(messageReportRepo)

func (*messageReportRepo) tableName() string {
	return "message_report"
}

// ReportMessage 举报消息
func (m *messageReportRepo) ReportMessage(messageReport model.MessageReport) error {
	db := config.GlobalConf.MysqlConn
	sqlFunc := func(tx *gorm.DB) *gorm.DB {
		return tx.Table(m.tableName()).Create(&messageReport)
	}
	if err := sqlFunc(db.Debug()).Error; err != nil {
		sqlStr := db.ToSQL(sqlFunc)
		return errors.Wrapf(config.ApiErrServer, "[提示]sql语句执行出错 sql内容：{ %s }\n[详情]%v\n", sqlStr, err)
	}
	return nil
}
