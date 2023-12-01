package service

import (
	"gitee.com/starlink-world/astro-im/internal/logic/domain/message_report/model"
	"gitee.com/starlink-world/astro-im/internal/logic/domain/message_report/repo"
	"gitee.com/starlink-world/astro-im/internal/logic/reqs"
	"time"
)

// ReportMessage 举报消息
func ReportMessage(req reqs.ReportMessageReq) error {
	now := time.Now().Unix()
	return repo.MessageReportRepo.ReportMessage(model.MessageReport{
		MessageID:  req.MessageID,
		UUID:       req.UUID,
		TargetUUID: req.TargetUUID,
		Email:      req.Email,
		Tag:        req.Tag,
		Reason:     req.Reason,
		CreateTime: now,
		UpdateTime: now,
	})
}
