package repo

import (
	"context"
	"gitee.com/starlink-world/astro-im/config"
	"gitee.com/starlink-world/astro-im/internal/logic/domain/group/entity"
	"gitee.com/starlink-world/astro-im/internal/logic/domain/group/repo"
	"gitee.com/starlink-world/astro-im/internal/logic/domain/message/model"
	"gitee.com/starlink-world/astro-im/internal/logic/reqs"
	"gitee.com/starlink-world/astro-im/pkg/proto/pb"
	"github.com/go-redis/redis/v8"
	"github.com/pkg/errors"
	"google.golang.org/protobuf/proto"
	"gorm.io/gorm"
	"time"
)

const (
	messageTableNum = 1

	OfflineMessageCache    = "IM:MESSAGE_CACHE:"
	OfflineMessageExpire   = 7 * 24 * time.Hour
	OfflineMessagePerBatch = 200
	OfflineMessagePerPart  = 30
)

type messageRepo struct{}

var MessageRepo = new(messageRepo)

func (*messageRepo) tableName() string {
	return "message"
}

// Save 插入一条消息
func (d *messageRepo) Save(message model.Message) error {
	db := config.GlobalConf.MysqlConn
	sqlFunc := func(tx *gorm.DB) *gorm.DB {
		return tx.Table(d.tableName()).Create(&message)
	}
	if err := sqlFunc(db.Debug()).Error; err != nil {
		sqlStr := db.ToSQL(sqlFunc)
		return errors.Wrapf(config.ApiErrServer, "[提示]sql语句执行出错 sql内容：{ %s }\n[详情]%v\n", sqlStr, err)
	}
	return nil
}

func (d *messageRepo) SaveOfflineMsg(receiverUuid string, msg *pb.Message, now int64) error {
	rds := config.GlobalConf.RedisConn
	key := OfflineMessageCache + receiverUuid
	exists, err := rds.Exists(context.Background(), key).Result()
	if err != nil {
		return errors.Wrapf(config.ApiErrServer, "[提示]SaveOfflineMsg rds.Exists err\n[详情]%v\n", err)
	}

	msgBytes, err := proto.Marshal(msg)
	if err != nil {
		return errors.Wrapf(config.ApiErrServer, "[提示]SaveOfflineMsg proto.Marshal(msg) err\n[详情]%v\n", err)
	}

	err = rds.ZAdd(context.Background(), key, &redis.Z{
		Score:  float64(now),
		Member: msgBytes,
	}).Err()
	if err != nil {
		return errors.Wrapf(config.ApiErrServer, "[提示]SaveOfflineMsg rds.ZAdd err\n[详情]%v\n", err)
	}

	// 如果key之前不存在，则设置过期时间为7天
	if exists == 0 {
		err = rds.Expire(context.Background(), key, OfflineMessageExpire).Err()
		if err != nil {
			return errors.Wrapf(config.ApiErrServer, "[提示]SaveOfflineMsg rds.Exists err\n[详情]%v\n", err)
		}
	}

	return nil
}

// GetOfflineMsg 拉取离线消息
func (d *messageRepo) GetOfflineMsg(req reqs.GetOfflineMsgListReq) (reqs.GetOfflineMsgRes, error) {
	res := reqs.GetOfflineMsgRes{}

	key := OfflineMessageCache + req.UUID
	ctx := context.Background()
	rds := config.GlobalConf.RedisConn

	// 按分数（时间戳）升序获取200个成员
	messages, err := rds.ZRangeByScoreWithScores(ctx, key, &redis.ZRangeBy{
		Min:   "-inf",
		Max:   "+inf",
		Count: OfflineMessagePerBatch,
	}).Result()
	if err != nil {
		return res, errors.Wrapf(config.ApiErrServer, "[提示]rds.ZRangeByScoreWithScores err\n [详情]%v\n", err)
	}

	// 转换消息为model.Message并添加到结果列表中
	for _, message := range messages {
		msg := new(pb.Message)
		if err := proto.Unmarshal([]byte(message.Member.(string)), msg); err != nil {
			return res, err
		}
		res.MsgList = append(res.MsgList, msg)
	}

	// 检查是否有更多的消息
	count, err := rds.ZCard(ctx, key).Result()
	if err != nil {
		return res, err
	}

	// 如果还有更多的消息，设置More字段为true
	if count > OfflineMessagePerBatch {
		res.HasMore = true
	}

	// 删缓存
	if len(messages) > 0 {
		if _, err := rds.ZRemRangeByRank(ctx, key, 0, int64(len(messages)-1)).Result(); err != nil {
			return res, errors.Wrapf(config.ApiErrServer, "[提示]rds.ZRemRangeByRank err\n [详情]%v\n", err)
		}
	}

	return res, nil
}

// GetMessages 获取消息列表。
func (d *messageRepo) GetMessages(req reqs.GetMsgListReq) ([]byte, error) {
	//todo 过滤消息类型
	db := config.GlobalConf.MysqlConn
	querySql := `
		SELECT * FROM (
		  SELECT 
			t1.*,
			CASE
			  WHEN t1.from_uuid = ? THEN t1.to_uuid
			  ELSE t1.from_uuid
			END AS friend_uuid,
			(
			  SELECT COUNT(1) + 1 FROM message t2
			  WHERE (
				CASE
				  WHEN t2.from_uuid = ? THEN t2.to_uuid
				  ELSE t2.from_uuid
				END
			  ) = friend_uuid AND t2.send_time > t1.send_time
			) AS msg_rank
		  FROM message t1
		) t
		WHERE id>IFNULL((SELECT id FROM message WHERE message_id = ? LIMIT 1), 0)
		AND msg_rank <= ? AND (from_uuid = ? OR to_uuid = ?)
		ORDER BY send_time DESC
		LIMIT ?;`
	var msgList []*model.Message
	sqlFunc := func(tx *gorm.DB) *gorm.DB {
		return tx.Raw(querySql, req.UUID, req.UUID, req.LastMsgId, 20, req.UUID, req.UUID, 1000).Scan(&msgList)
	}
	if err := sqlFunc(db).Error; err != nil {
		sqlStr := db.ToSQL(sqlFunc)
		return nil, errors.Wrapf(config.ApiErrServer, "[提示]sql语句执行出错 sql内容：{ %s }\n[详情]%v\n", sqlStr, err)
	}

	var msgPbList []*pb.Message
	for i := range msgList {
		msg := msgList[i]
		msgPbList = append(msgPbList, &pb.Message{
			MessageId: msg.MessageId,
			Code:      msg.Code,
			Content:   msg.Content,
			Seq:       msg.Seq,
			SendTime:  msg.SendTime.UnixMilli(),
			Status:    pb.MessageStatus_MS_NORMAL,
		})
	}

	outPut := &pb.SyncResp{
		Messages: msgPbList,
		HasMore:  len(msgPbList) >= 1000,
	}
	data, err := proto.Marshal(outPut)
	if err != nil {
		return nil, errors.Wrapf(config.ApiErrServer, "[提示]proto.Marshal err\n [详情]%v\n", err)
	}

	return data, nil
}

func (d *messageRepo) PullGroupsLastOfflineMsg(req reqs.PullGroupsLastOfflineMsgReq) ([]reqs.PullGroupsLastOfflineMsgRes, error) {
	db := config.GlobalConf.MysqlConn
	querySql := `SELECT t3.to_uuid, t3.code, t3.content, t3.send_time, t3.status, t3.seq, t3.message_id, t4.last_ack_seq
				FROM message t3
				JOIN (
					SELECT g_uuid, last_ack_seq
					FROM group_user
					WHERE user_id = ?
				) t4 ON t3.to_uuid = t4.g_uuid AND t3.code=?
				JOIN (
					SELECT MAX(seq) AS seq, to_uuid
					FROM message t1
					JOIN (
						SELECT g_uuid, last_ack_seq
						FROM group_user
						WHERE user_id = ?
					) t2 ON t1.to_uuid = t2.g_uuid and t1.code=?
					GROUP BY to_uuid
				) t5 ON t3.to_uuid = t5.to_uuid AND t3.seq = t5.seq
				WHERE t3.seq>t4.last_ack_seq
				ORDER BY t3.send_time`

	sqlFunc := func(tx *gorm.DB) *gorm.DB {
		return tx.Raw(querySql, req.UUID, pb.PushCode_PC_GROUP_MESSAGE, req.UUID, pb.PushCode_PC_GROUP_MESSAGE)
	}

	rows, err := sqlFunc(db).Rows()
	if err != nil {
		sqlStr := db.ToSQL(sqlFunc)
		return nil, errors.Wrapf(config.ApiErrServer, "[提示]sql语句执行出错 sql内容：{ %s }\n[详情]%v\n", sqlStr, err)
	}

	res := make([]reqs.PullGroupsLastOfflineMsgRes, 0)

	for rows.Next() {
		var (
			toUUID     string
			content    []byte
			code       int32
			status     pb.MessageStatus
			sendTime   time.Time
			seq        int64
			messageID  int64
			lastAckSeq int64
		)

		if err = rows.Scan(&toUUID, &code, &content, &sendTime, &status, &seq, &messageID, &lastAckSeq); err != nil {
			return nil, errors.Wrapf(config.ApiErrServer, "[提示]rows.Scan err：\n[详情]%v\n", err)
		}

		var unreadNum int32
		if lastAckSeq == 0 {
			lastSeqBeforeVisible, err := repo.GroupRepo.GetLastSeqBeforeVisible(toUUID)
			if err != nil {
				return nil, err
			}

			if lastSeqBeforeVisible == 0 {
				continue
			} else {
				unreadNum = int32(seq) - lastSeqBeforeVisible
			}
		} else {
			unreadNum = int32(seq) - int32(lastAckSeq)
		}

		res = append(res, reqs.PullGroupsLastOfflineMsgRes{
			GUuid: toUUID,
			LastMsg: &pb.Message{
				MessageId: messageID,
				Code:      code,
				Content:   content,
				Seq:       seq,
				SendTime:  sendTime.UnixMilli(),
				Status:    status,
			},
			UnreadNum: unreadNum,
		})
	}

	return res, nil
}

func (d *messageRepo) PullGroupsTotalOfflineMsg(req reqs.PullGroupsTotalOfflineMsgReq) (*reqs.PullGroupsTotalOfflineMsgRes, error) {
	db := config.GlobalConf.MysqlConn

	// 检查用户是否已经是群组成员
	var gu entity.GroupUser
	if err := db.Table("group_user").Where("g_uuid = ? AND user_id = ?", req.GUuid, req.MUuid).Scan(&gu).Error; err != nil {
		return nil, errors.Wrapf(config.ApiErrServer, "Error checking member group existence: %v", err)
	}

	if gu.Id == 0 {
		return nil, errors.Wrap(config.ApiErrNotGroupUser, "")
	}

	var querySql string
	if req.LastSeq == 0 { //拉取第一页消息
		querySql = `SELECT last_ack_seq FROM group_user WHERE g_uuid=? AND user_id=?`
		sqlFunc := func(tx *gorm.DB) *gorm.DB {
			return tx.Raw(querySql, req.GUuid, req.MUuid).Scan(&req.LastSeq)
		}
		if err := sqlFunc(db).Error; err != nil {
			sqlStr := db.ToSQL(sqlFunc)
			return nil, errors.Wrapf(config.ApiErrServer, "[提示]sql语句执行出错 sql内容：{ %s }\n[详情]%v\n", sqlStr, err)
		}
	}

	var count int32
	querySql = `SELECT count(1) FROM message WHERE to_uuid=? AND seq>? AND code=?`
	sqlFunc := func(tx *gorm.DB) *gorm.DB {
		return tx.Raw(querySql, req.GUuid, req.LastSeq, pb.PushCode_PC_GROUP_MESSAGE).Scan(&count)
	}
	if err := sqlFunc(db).Error; err != nil {
		sqlStr := db.ToSQL(sqlFunc)
		return nil, errors.Wrapf(config.ApiErrServer, "[提示]sql语句执行出错 sql内容：{ %s }\n[详情]%v\n", sqlStr, err)
	}

	querySql = `SELECT code, content, send_time, status, seq, message_id
               FROM message
               WHERE to_uuid=? AND seq>? AND code=?
               LIMIT ?`
	sqlFunc = func(tx *gorm.DB) *gorm.DB {
		return tx.Raw(querySql, req.GUuid, req.LastSeq, pb.PushCode_PC_GROUP_MESSAGE, OfflineMessagePerBatch)
	}

	rows, err := sqlFunc(db).Rows()
	if err != nil {
		sqlStr := db.ToSQL(sqlFunc)
		return nil, errors.Wrapf(config.ApiErrServer, "[提示]sql语句执行出错 sql内容：{ %s }\n[详情]%v\n", sqlStr, err)
	}

	var (
		lastReq int64 //每次拉取消息的最后一个序号
		msgList []*pb.Message
	)

	for rows.Next() {
		var (
			content   []byte
			code      int32
			status    pb.MessageStatus
			sendTime  time.Time
			seq       int64
			messageID int64
		)
		if err = rows.Scan(&code, &content, &sendTime, &status, &seq, &messageID); err != nil {
			return nil, errors.Wrapf(config.ApiErrServer, "[提示]rows.Scan err：\n[详情]%v\n", err)
		}

		if seq > lastReq {
			lastReq = seq
		}

		msgList = append(msgList, &pb.Message{
			MessageId: messageID,
			Code:      code,
			Content:   content,
			Seq:       seq,
			SendTime:  sendTime.UnixMilli(),
			Status:    status,
		})
	}

	return &reqs.PullGroupsTotalOfflineMsgRes{
		MsgList: msgList,
		HasMore: count > OfflineMessagePerBatch,
		LastSeq: lastReq,
	}, nil
}

func (d *messageRepo) PullGroupsPartOfflineMsg(req reqs.PullGroupsPartOfflineMsgReq) (*reqs.PullGroupsPartOfflineMsgRes, error) {
	db := config.GlobalConf.MysqlConn

	// 检查用户是否已经是群组成员
	var gu entity.GroupUser
	if err := db.Table("group_user").Where("g_uuid = ? AND user_id = ?", req.GUuid, req.MUuid).Scan(&gu).Error; err != nil {
		return nil, errors.Wrapf(config.ApiErrServer, "Error checking member group existence: %v", err)
	}

	if gu.Id == 0 {
		return nil, errors.Wrap(config.ApiErrNotGroupUser, "")
	}

	var querySql string
	var sqlFunc func(tx *gorm.DB) *gorm.DB

	var lastAckSeq int64
	querySql = `SELECT last_ack_seq FROM group_user WHERE g_uuid=? AND user_id=?`
	sqlFunc = func(tx *gorm.DB) *gorm.DB {
		return tx.Raw(querySql, req.GUuid, req.MUuid).Scan(&lastAckSeq)
	}
	if err := sqlFunc(db).Error; err != nil {
		sqlStr := db.ToSQL(sqlFunc)
		return nil, errors.Wrapf(config.ApiErrServer, "[提示]sql语句执行出错 sql内容：{ %s }\n[详情]%v\n", sqlStr, err)
	}

	if req.MsgNum == 0 {
		req.MsgNum = OfflineMessagePerPart
	}

	if req.LastSeq == 0 {
		querySql = `SELECT code, content, send_time, status, seq, message_id
			   FROM message
			   WHERE to_uuid=? AND code=? AND seq>?
			   ORDER BY seq DESC
			   LIMIT ?`
		sqlFunc = func(tx *gorm.DB) *gorm.DB {
			return tx.Raw(querySql, req.GUuid, pb.PushCode_PC_GROUP_MESSAGE, lastAckSeq, req.MsgNum)
		}
	} else {
		querySql = `SELECT code, content, send_time, status, seq, message_id
			   FROM message
			   WHERE to_uuid=? AND code=? AND seq<=? AND seq>?
			   ORDER BY seq DESC
			   LIMIT ?`
		sqlFunc = func(tx *gorm.DB) *gorm.DB {
			return tx.Raw(querySql, req.GUuid, pb.PushCode_PC_GROUP_MESSAGE, req.LastSeq, lastAckSeq, req.MsgNum)
		}
	}

	rows, err := sqlFunc(db).Rows()
	if err != nil {
		sqlStr := db.ToSQL(sqlFunc)
		return nil, errors.Wrapf(config.ApiErrServer, "[提示]sql语句执行出错 sql内容：{ %s }\n[详情]%v\n", sqlStr, err)
	}

	var msgList []*pb.Message

	for rows.Next() {
		var (
			content   []byte
			code      int32
			status    pb.MessageStatus
			sendTime  time.Time
			seq       int64
			messageID int64
		)
		if err = rows.Scan(&code, &content, &sendTime, &status, &seq, &messageID); err != nil {
			return nil, errors.Wrapf(config.ApiErrServer, "[提示]rows.Scan err：\n[详情]%v\n", err)
		}

		msgList = append(msgList, &pb.Message{
			MessageId: messageID,
			Code:      code,
			Content:   content,
			Seq:       seq,
			SendTime:  sendTime.UnixMilli(),
			Status:    status,
		})
	}

	var nextSeq *int64
	var hasMore bool
	if len(msgList) == 0 {
		nextSeq = nil
		hasMore = false
	} else {
		s := msgList[len(msgList)-1].Seq - 1
		nextSeq = &s
		hasMore = *nextSeq != lastAckSeq
	}

	return &reqs.PullGroupsPartOfflineMsgRes{
		MsgList: msgList,
		Count:   len(msgList),
		NextSeq: nextSeq,
		HasMore: hasMore,
	}, nil
}
