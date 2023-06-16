package service

import (
	"gitee.com/starlink-world/astro-im/internal/connect"
	"gitee.com/starlink-world/astro-im/internal/logic/domain/message/model"
	"gitee.com/starlink-world/astro-im/internal/logic/domain/message/repo"
	"gitee.com/starlink-world/astro-im/internal/logic/reqs"
	//"gitee.com/starlink-world/astro-im/pkg/logger"
	"gitee.com/starlink-world/astro-im/pkg/proto/pb"
	//"go.uber.org/zap"
	"time"
)

const MessageLimit = 50 // 最大消息同步数量

const MaxSyncBufLen = 65536 // 最大字节数组长度

type messageService struct{}

var MessageService = new(messageService)

//// Sync 消息同步
//func (*messageService) Sync(ctx context.Context, userId, seq int64) (*pb.SyncResp, error) {
//	messages, hasMore, err := MessageService.ListByUserIdAndSeq(ctx, userId, seq)
//	if err != nil {
//		return nil, err
//	}
//	pbMessages := model.MessagesToPB(messages)
//	length := len(pbMessages)
//
//	resp := &pb.SyncResp{Messages: pbMessages, HasMore: hasMore}
//	bytes, err := proto.Marshal(resp)
//	if err != nil {
//		return nil, err
//	}
//
//	// 如果字节数组大于一个包的长度，需要减少字节数组
//	for len(bytes) > MaxSyncBufLen {
//		length = length * 2 / 3
//		resp = &pb.SyncResp{Messages: pbMessages[0:length], HasMore: true}
//		bytes, err = proto.Marshal(resp)
//		if err != nil {
//			return nil, err
//		}
//	}
//
//	return resp, nil
//}

//// ListByUserIdAndSeq 查询消息
//func (*messageService) ListByUserIdAndSeq(ctx context.Context, userId, seq int64) ([]model.Message, bool, error) {
//	var err error
//	// 每个设备最新的seq从redis缓存中读取，具体未读过的离线消息列表从mysql中读取
//	// seq为0时，自动查询各个设备最新的seq（说明该用户已读过seq及seq以前的消息）；seq不为0时，查询seq之后的消息
//	if seq == 0 {
//		seq, err = DeviceAckService.GetMaxByUserId(ctx, userId)
//		if err != nil {
//			return nil, false, err
//		}
//	}
//	return repo.MessageRepo.ListBySeq(userId, seq, MessageLimit)
//}

// SendToUser 将消息发送给用户
func SendToUser(req reqs.SendMessageToFriendReq, isPersist bool) error {
	var (
		seq int64 = 0
		err error
	)

	nowMili := time.Now().UnixMilli()

	msg := &pb.Message{
		Code:     int32(pb.PushCode_PC_USER_MESSAGE),
		Content:  []byte(req.Content),
		SendTime: nowMili,
		Status:   pb.MessageStatus_MS_NORMAL,
	}

	if isPersist {
		// 可以认为，序列号是后端给的，自增
		seq, err = SeqService.GetUserNext(req.ReceiverUuid)
		if err != nil {
			return err
		}

		msg.Seq = seq

		selfMessage := model.Message{
			FromUuid:  req.FromUuid,
			ToUuid:    req.ReceiverUuid,
			RequestId: nowMili,
			Code:      int32(pb.PushCode_PC_USER_MESSAGE),
			Content:   []byte(req.Content),
			Seq:       seq,
			SendTime:  time.Unix(0, nowMili*1000000),
			Status:    int32(pb.MessageStatus_MS_NORMAL),
		}
		err = repo.MessageRepo.Save(selfMessage)
		if err != nil {
			return err
		}
	}

	// 获取设备对应的TCP连接
	conn := connect.GetConn(req.ReceiverUuid)
	if conn == nil {
		// 消息接收者不在线
		return nil
	}

	conn.Send(pb.PackageType_PT_MESSAGE, nowMili, msg, nil)

	return nil
}

//// SendToDevice 将消息发送给设备
//func (*messageService) SendToDevice(ctx context.Context, device *pb.Device, message *pb.Message) error {
//	logger.Logger.Debug("[SendToDevice] start")
//	rCtx := picker.ContextWithAddr(ctx, device.ConnAddr)
//	logger.Logger.Debug("[SendToDevice]", zap.String("device.ConnAddr", device.ConnAddr))
//	_, err := rpc.GetConnectIntClient().DeliverMessage(rCtx, &pb.DeliverMessageReq{
//		DeviceId: device.DeviceId,
//		Message:  message,
//	})
//	if err != nil {
//		logger.Logger.Error("SendToDevice error", zap.Error(err))
//		return err
//	}
//
//	// todo 其他推送厂商
//	return nil
//}
//
//func (*messageService) AddSenderInfo(sender *pb.Sender) {
//	user, err := rpc.GetBusinessIntClient().GetUser(context.TODO(), &pb.GetUserReq{UserId: sender.UserId})
//	if err == nil && user != nil {
//		sender.AvatarUrl = user.User.AvatarUrl
//		sender.Nickname = user.User.Nickname
//		sender.Extra = user.User.Extra
//	}
//}
