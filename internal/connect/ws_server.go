package connect

import (
	"fmt"
	"gitee.com/starlink-world/astro-im/config"
	"gitee.com/starlink-world/astro-im/pkg/util"
	uuidpkg "github.com/google/uuid"
	"go.uber.org/zap"
	"net/http"
	"sync"

	"gitee.com/starlink-world/astro-im/pkg/logger"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  8 * 1024,
	WriteBufferSize: 8 * 1024,
}

// StartWSServer 启动WebSocket服务器
func StartWSServer(wsServer *http.Server, conf *config.GlobalConfig) error {
	//HubStart()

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

	// 压测使用
	if uuid == "" {
		uuid = uuidpkg.New().String()
	}
	upgrader.CheckOrigin = func(r *http.Request) bool {
		return true
	}

	//upgrader.CheckOrigin = func(r *http.Request) bool {
	//	isPass, err := Auth(uuid, token, source)
	//	if err != nil {
	//		logger.Error("[handleWebSocketConnection] Auth err", zap.String("uuid", uuid), zap.Error(err))
	//	}
	//	return isPass
	//}

	logger.Debug("[handleWebSocketConnection]", zap.String("uuid", uuid), zap.String("token", token))

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		fmt.Println("Failed to upgrade connection:", err)
		return
	}
	defer conn.Close()

	wc := &WsConn{
		WS:           conn,
		Uuid:         uuid,
		Source:       source,
		endWritePump: make(chan struct{}),
	}

	wc.SetSessionToken(token)

	SetConn(wc)

	DoConn(wc)
}

// DoConn 处理连接
func DoConn(wc *WsConn) {
	defer util.RecoverPanic(logger.Logger)

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		wc.writePump()
	}()

	wc.readPump()
	close(wc.endWritePump)
	wg.Wait()

	if wc.Uuid != "" {
		DeleteConn(wc)
	}
}
