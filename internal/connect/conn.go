package connect

import (
	"gitee.com/starlink-world/astro-im/config"
	"gitee.com/starlink-world/astro-im/pkg/logger"
	"gitee.com/starlink-world/astro-im/pkg/proto/pb"
	"go.uber.org/zap"

	//"gim/config"
	//"gim/pkg/grpclib"
	//"gim/pkg/logger"
	//"gim/pkg/protocol/pb"
	//"gim/pkg/rpc"
	"sync"
	"time"

	//"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	//
	//"github.com/alberliu/gn"
	"github.com/gorilla/websocket"
)

type WsConn struct {
	WSMutex sync.Mutex      // WS写锁
	WS      *websocket.Conn // websocket连接
	Uuid    string          // 用户uuid
	Token   string
	Source  string
}

// WriteToWS 消息写入WebSocket
func (c *WsConn) WriteToWS(bytes []byte) error {
	c.WSMutex.Lock()
	defer c.WSMutex.Unlock()

	err := c.WS.SetWriteDeadline(time.Now().Add(10 * time.Millisecond))
	if err != nil {
		return err
	}
	return c.WS.WriteMessage(websocket.BinaryMessage, bytes)
}

// Close 关闭
func (c *WsConn) Close() error {
	// 取消设备和连接的对应关系
	if c.Uuid != "" {
		DeleteConn(c.Uuid)
	}

	return c.WS.Close()
}

//func (c *Conn) GetAddr() string {
//	if c.CoonType == CoonTypeTCP {
//		return c.TCP.GetAddr()
//	} else if c.CoonType == ConnTypeWS {
//		return c.WS.RemoteAddr().String()
//	}
//	return ""
//}

// HandleMessage 消息处理
//func (c *Conn) HandleMessage(bytes []byte) {
//	var input = new(pb.Input)
//	err := proto.Unmarshal(bytes, input)
//	if err != nil {
//		logger.Logger.Error("unmarshal error", zap.Error(err), zap.Int("len", len(bytes)))
//		return
//	}
//	logger.Logger.Debug("HandleMessage", zap.Any("input", input))
//
//	// 对未登录的用户进行拦截
//	if input.Type != pb.PackageType_PT_SIGN_IN && c.UserId == 0 {
//		// 应该告诉用户没有登录
//		return
//	}
//
//	switch input.Type {
//	case pb.PackageType_PT_SIGN_IN:
//		c.SignIn(input)
//	case pb.PackageType_PT_SYNC:
//		c.Sync(input)
//	case pb.PackageType_PT_HEARTBEAT:
//		c.Heartbeat(input)
//	case pb.PackageType_PT_MESSAGE:
//		// client发来的正常的消息都要先发送给logic服务，最后由本connect服务的DeliverMessage方法进行处理
//		// 所以这里只处理client应用级的ack消息
//		c.MessageACK(input)
//	case pb.PackageType_PT_SUBSCRIBE_ROOM:
//		c.SubscribedRoom(input)
//	default:
//		logger.Logger.Error("handler switch other")
//	}
//}

// Send 下发消息
func (c *WsConn) Send(pt pb.PackageType, requestId int64, message proto.Message, apiErr *config.ApiError) {
	var output = pb.Output{
		Type:      pt,
		RequestId: requestId,
	}

	if apiErr != nil {
		output.Code = int32(apiErr.Code)
		output.Message = apiErr.Msg
	}

	if message != nil {
		msgBytes, err := proto.Marshal(message)
		if err != nil {
			logger.Error("[(c *WsConn) Send] proto.Marshal(message) err", zap.Error(err), zap.Int64("requestId", requestId))
			return
		}
		output.Data = msgBytes
	}

	outputBytes, err := proto.Marshal(&output)
	if err != nil {
		logger.Error("[(c *WsConn) Send] proto.Marshal(&output) err", zap.Error(err), zap.Int64("requestId", requestId))
		return
	}

	err = c.WriteToWS(outputBytes)
	if err != nil {
		logger.Error("[(c *WsConn) Send] c.WriteToWS err", zap.Error(err))
		c.Close()
		return
	}
}

// SignIn 登录
//func (c *Conn) SignIn(input *pb.Input) {
//	logger.Logger.Debug("[connect] TCP服务器开始处理登录消息")
//	var signIn pb.SignInInput
//	err := proto.Unmarshal(input.Data, &signIn)
//	if err != nil {
//		logger.Sugar.Error(err)
//		return
//	}
//
//	logger.Logger.Debug("[connect] TCP服务器解析请求信息", zap.Any("signIn", signIn))
//
//	logger.Logger.Debug("[connect] TCP服务器请求logic服务")
//
//	_, err = rpc.GetLogicIntClient().ConnSignIn(grpclib.ContextWithRequestId(context.TODO(), input.RequestId), &pb.ConnSignInReq{
//		UserId:     signIn.UserId,
//		DeviceId:   signIn.DeviceId,
//		Token:      signIn.Token,
//		ConnAddr:   config.Config.ConnectLocalAddr,
//		ClientAddr: c.GetAddr(),
//	})
//
//	logger.Logger.Debug("[connect] TCP服务器把请求logic服务后的错误信息发给客户")
//	c.Send(pb.PackageType_PT_SIGN_IN, input.RequestId, nil, err)
//	if err != nil {
//		return
//	}
//
//	c.UserId = signIn.UserId
//	c.DeviceId = signIn.DeviceId
//	SetConn(signIn.DeviceId, c)
//}

// Sync 消息同步
//func (c *Conn) Sync(input *pb.Input) {
//	var sync pb.SyncInput
//	err := proto.Unmarshal(input.Data, &sync)
//	if err != nil {
//		logger.Sugar.Error(err)
//		return
//	}
//
//	resp, err := rpc.GetLogicIntClient().Sync(grpclib.ContextWithRequestId(context.TODO(), input.RequestId), &pb.SyncReq{
//		UserId:   c.UserId,
//		DeviceId: c.DeviceId,
//		Seq:      sync.Seq,
//	})
//
//	var message proto.Message
//	if err == nil {
//		message = &pb.SyncOutput{Messages: resp.Messages, HasMore: resp.HasMore}
//	}
//	c.Send(pb.PackageType_PT_SYNC, input.RequestId, message, err)
//}

//// Heartbeat 心跳
//func (c *Conn) Heartbeat(input *pb.Input) {
//	c.Send(pb.PackageType_PT_HEARTBEAT, input.RequestId, nil, nil)
//
//	logger.Sugar.Infow("heartbeat", "device_id", c.DeviceId, "user_id", c.UserId)
//}
//
//// MessageACK 消息收到回执
//func (c *Conn) MessageACK(input *pb.Input) {
//	var messageACK pb.MessageACK
//	err := proto.Unmarshal(input.Data, &messageACK)
//	if err != nil {
//		logger.Sugar.Error(err)
//		return
//	}
//
//	_, _ = rpc.GetLogicIntClient().MessageACK(grpclib.ContextWithRequestId(context.TODO(), input.RequestId), &pb.MessageACKReq{
//		UserId:      c.UserId,
//		DeviceId:    c.DeviceId,
//		DeviceAck:   messageACK.DeviceAck,
//		ReceiveTime: messageACK.ReceiveTime,
//	})
//}
//
//// SubscribedRoom 订阅房间
//func (c *Conn) SubscribedRoom(input *pb.Input) {
//	var subscribeRoom pb.SubscribeRoomInput
//	err := proto.Unmarshal(input.Data, &subscribeRoom)
//	if err != nil {
//		logger.Sugar.Error(err)
//		return
//	}
//
//	SubscribedRoom(c, subscribeRoom.RoomId)
//	c.Send(pb.PackageType_PT_SUBSCRIBE_ROOM, input.RequestId, nil, nil)
//	_, err = rpc.GetLogicIntClient().SubscribeRoom(context.TODO(), &pb.SubscribeRoomReq{
//		UserId:   c.UserId,
//		DeviceId: c.DeviceId,
//		RoomId:   subscribeRoom.RoomId,
//		Seq:      subscribeRoom.Seq,
//		ConnAddr: config.Config.ConnectLocalAddr,
//	})
//	if err != nil {
//		logger.Logger.Error("SubscribedRoom error", zap.Error(err))
//	}
//}
