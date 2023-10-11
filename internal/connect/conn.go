package connect

import (
	"gitee.com/starlink-world/astro-im/config"
	"gitee.com/starlink-world/astro-im/internal/logic/domain/message/repo"
	"gitee.com/starlink-world/astro-im/pkg/logger"
	"gitee.com/starlink-world/astro-im/pkg/proto/pb"
	"go.uber.org/zap"
	"io"
	"sync/atomic"

	"sync"
	"time"

	//"google.golang.org/grpc/status"
	"github.com/gorilla/websocket"
	"google.golang.org/protobuf/proto"
)

const (
	SocketMaxMessageSizeKb = 8 * 1024
	pongWaitTime           = 100 * time.Second
	pingInterval           = (pongWaitTime * 6) / 10
	authCheckInterval      = 5 * time.Second
	writeWaitTime          = 30 * time.Second
)

type WsConn struct {
	WSMutex      sync.Mutex      // WS写锁
	WS           *websocket.Conn // websocket连接
	endWritePump chan struct{}
	Uuid         string // 用户uuid
	Source       string
	Token        atomic.Value
}

func (c *WsConn) GetSessionToken() string {
	return c.Token.Load().(string)
}

func (c *WsConn) SetSessionToken(v string) {
	c.Token.Store(v)
}

func (c *WsConn) logSocketErr(source string, err error) {
	// browsers will appear as CloseNoStatusReceived
	if websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseNoStatusReceived) {
		logger.Debug(source+": client side closed socket", zap.String("uuid", c.Uuid))
	} else {
		logger.Debug(source+": closing websocket", zap.String("uuid", c.Uuid), zap.Error(err))
	}
}

// WriteToWS 消息写入WebSocket
func (c *WsConn) WriteToWS(msgType int, bytes []byte) error {
	c.WSMutex.Lock()
	defer c.WSMutex.Unlock()

	err := c.WS.SetWriteDeadline(time.Now().Add(writeWaitTime))
	if err != nil {
		return err
	}
	return c.WS.WriteMessage(msgType, bytes)
}

// Close 关闭
func (c *WsConn) Close() error {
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
func (c *WsConn) HandleMessage(bytes []byte) {
	// todo 前端发的旧消息需要改造
	/*
	 {"signal":"DISCONNECT","subSignal":"NONE","messageId":0,"content":{"clearSession":1}}
	*/
	var input = new(pb.Input)
	err := proto.Unmarshal(bytes, input)
	if err != nil {
		logger.Error("unmarshal error", zap.Error(err), zap.Int("len", len(bytes)))
		return
	}
	logger.Debug("HandleMessage", zap.Any("input", input))

	// 对未登录的用户进行拦截
	if input.Type != pb.PackageType_PT_SIGN_IN && c.Uuid == "" {
		// 应该告诉用户没有登录
		return
	}

	switch input.Type {
	case pb.PackageType_PT_MESSAGE:
		// 暂时没用
		c.MessageACK(input)
	default:
		logger.Error("handler switch other")
	}
}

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

	err = c.WriteToWS(websocket.BinaryMessage, outputBytes)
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

// MessageACK 消息收到回执
func (c *WsConn) MessageACK(input *pb.Input) {
	var messageACK pb.MessageACK
	err := proto.Unmarshal(input.Data, &messageACK)
	if err != nil {
		logger.Error("[MessageACK] proto.Unmarshal err", zap.Error(err))
		return
	}

	if err = repo.DeviceACKRepo.Set(c.Uuid, messageACK.Target, messageACK.DeviceAck); err != nil {
		logger.Error("[MessageACK] DeviceACKRepo.Set", zap.Error(err))
		return
	}
}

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

func (c *WsConn) readPump() {
	defer c.Close()

	c.WS.SetReadLimit(SocketMaxMessageSizeKb)
	c.WS.SetReadDeadline(time.Now().Add(pongWaitTime)) //超出这个时间如果还没读到消息，wc.WS.NextReader()那边就会返回错误
	c.WS.SetPongHandler(func(string) error {
		if err := c.WS.SetReadDeadline(time.Now().Add(pongWaitTime)); err != nil {
			return err
		}

		isPass, err := Auth(c.Uuid, c.GetSessionToken(), c.Source)
		if err != nil {
			logger.Error("[readPump] Auth err", zap.String("uuid", c.Uuid), zap.Error(err))
		}

		if !isPass {
			c.SetSessionToken("")
		}
		return nil
	})

	for {
		// todo 这里报错可能直接中断程序，可能需要recover，复现方法是使用mattermost的连接管理，并本机启动17000个连接
		_, rd, err := c.WS.NextReader()
		if err != nil {
			c.logSocketErr("websocket.NextReader", err)
			return
		}

		data, err := io.ReadAll(rd)
		if err != nil {
			logger.Error("io.ReadAll", zap.Error(err))
			return
		}

		c.HandleMessage(data)
	}
}

func (c *WsConn) writePump() {
	ticker := time.NewTicker(pingInterval)
	authTicker := time.NewTicker(authCheckInterval)

	defer func() {
		ticker.Stop()
		authTicker.Stop()
		c.WS.Close()
	}()

	for {
		select {
		case <-ticker.C:
			if err := c.WriteToWS(websocket.PingMessage, []byte{}); err != nil {
				c.logSocketErr("websocket.ticker", err)
				return
			}

		case <-c.endWritePump:
			return

		case <-authTicker.C:
			if c.GetSessionToken() == "" {
				logger.Debug("websocket.authTicker: did not authenticate", zap.Any("ip_address", c.WS.RemoteAddr()), zap.String("uuid", c.Uuid))
				return
			}
			authTicker.Stop()
		}
	}
}
