package connect

import (
	"fmt"
	"gitee.com/starlink-world/astro-im/config"
	"go.uber.org/zap"
	"net/http"

	"gitee.com/starlink-world/astro-im/pkg/logger"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  8 * 1024,
	WriteBufferSize: 8 * 1024,
}

// StartWSServer 启动WebSocket服务器
func StartWSServer(wsServer *http.Server, conf *config.GlobalConfig) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/connect", handleWebSocketConnection)

	wsServer.Addr = conf.ConfToml.Domain.WsAddr
	wsServer.Handler = mux

	logger.Info("websocket server start", zap.String("addr", wsServer.Addr))
	err := wsServer.ListenAndServe()
	if err != nil && err != http.ErrServerClosed {
		return err
	}

	return nil
}

func handleWebSocketConnection(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	uuid := query.Get("uuid")
	token := query.Get("token")
	source := query.Get("source")
	logger.Debug("[handleWebSocketConnection]", zap.String("uuid", uuid), zap.String("token", token))

	upgrader.CheckOrigin = func(r *http.Request) bool {
		isPass, err := Auth(uuid, token, source)
		if err != nil {
			logger.Error("[handleWebSocketConnection] Auth err", zap.Error(err))
		}
		return isPass
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		fmt.Println("Failed to upgrade connection:", err)
		return
	}
	defer conn.Close()

	wc := &WsConn{
		WS:     conn,
		Uuid:   uuid,
		Token:  token,
		Source: source,
	}

	SetConn(uuid, wc)

	for {
		messageType, message, err := conn.ReadMessage()
		if err != nil {
			// Check if client has closed connection
			if websocket.IsCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				fmt.Println("WebSocket connection closed by client:", err)
			} else {
				fmt.Println("Failed to read message from WebSocket:", err)
			}
			return
		}

		fmt.Println("Received message:", string(message))

		err = conn.WriteMessage(messageType, message)
		if err != nil {
			fmt.Println("Failed to write message:", err)
			return
		}
	}
}

//func wsHandler(w http.ResponseWriter, r *http.Request) {
//	wsConn, err := upgrader.Upgrade(w, r, nil)
//	if err != nil {
//		logger.Sugar.Error(err)
//		return
//	}
//
//	conn := &Conn{
//		CoonType: ConnTypeWS,
//		WS:       wsConn,
//	}
//	DoConn(conn)
//}
//
//// DoConn 处理连接
//func DoConn(conn *Conn) {
//	defer util.RecoverPanic()
//
//	for {
//		err := conn.WS.SetReadDeadline(time.Now().Add(12 * time.Minute))
//		if err != nil {
//			HandleReadErr(conn, err)
//			return
//		}
//		_, data, err := conn.WS.ReadMessage()
//		if err != nil {
//			HandleReadErr(conn, err)
//			return
//		}
//
//		conn.HandleMessage(data)
//	}
//}
//
//// HandleReadErr 读取conn错误
//func HandleReadErr(conn *Conn, err error) {
//	logger.Logger.Debug("read tcp error：", zap.Int64("user_id", conn.UserId),
//		zap.Int64("device_id", conn.DeviceId), zap.Error(err))
//	str := err.Error()
//	// 服务器主动关闭连接
//	if strings.HasSuffix(str, "use of closed network connection") {
//		return
//	}
//
//	conn.Close()
//	// 客户端主动关闭连接或者异常程序退出
//	if err == io.EOF {
//		return
//	}
//	// SetReadDeadline 之后，超时返回的错误
//	if strings.HasSuffix(str, "i/o timeout") {
//		return
//	}
//}
