package repo

import (
	"context"
	"gitee.com/starlink-world/astro-im/config"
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

// GetMessages 获取消息列表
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
