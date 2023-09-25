package connect

import (
	"fmt"
	uuidpkg "github.com/google/uuid"
	"github.com/gorilla/websocket"
	"os"
	"os/signal"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

// 连接数测试，batch是并发量，successNum是成功的连接数
// 必须在终端执行go test，才能确保程序退出时能够及时关闭所有client
func TestWSServerCapacity(t *testing.T) {
	// 创建并启动大量WebSocket客户端连接
	batch := 100 // 调整此数以测试不同的连接数量
	successNum := int32(0)
	wg := sync.WaitGroup{}
	wg.Add(batch)
	numOneBatch := 15
	clients := make([]*websocket.Conn, 0, batch*numOneBatch) // 用于存储所有WebSocket客户端

	for i := 0; i < batch; i++ {
		go func(index int, wg *sync.WaitGroup) {
			defer wg.Done()
			// 创建WebSocket客户端连接
			for j := 0; j < numOneBatch; j++ {
				client, err := createWebSocketClient()
				if err != nil {
					for _, c := range clients {
						if c != nil {
							c.Close()
						}
					}
					os.Exit(1)
				}
				clients = append(clients, client) // 将客户端添加到切片中，以便稍后关闭

				atomic.AddInt32(&successNum, 1)
				time.Sleep(time.Millisecond * 10)
			}
			// 在这里可以编写逻辑来模拟客户端连接WebSocket服务器
			// 例如，发送和接收WebSocket消息等
		}(i, &wg)
	}

	wg.Wait()
	fmt.Println("successNum:", successNum)

	// 创建信号捕获通道
	signalCh := make(chan os.Signal, 1)
	signal.Notify(signalCh, syscall.SIGINT, syscall.SIGTERM)

	// 等待信号
	<-signalCh

	// 在程序接收到信号后关闭所有WebSocket客户端连接
	for _, client := range clients {
		if client != nil {
			client.Close()
		}
	}

	fmt.Println("Program terminated. Closed all WebSocket clients.")
}

func createWebSocketClient() (*websocket.Conn, error) {
	// 创建WebSocket客户端连接
	// 这里需要根据实际情况设置WebSocket服务器的地址
	uuid := uuidpkg.New().String()
	fmt.Println("uuid:", uuid)
	//serverAddr := fmt.Sprintf("ws://127.0.0.1:28108/connect?uuid=%s&token=123&source=app", uuid)
	serverAddr := fmt.Sprintf("ws://54.89.254.247:9395/connect?uuid=%s&token=123&source=app", uuid)
	client, _, err := websocket.DefaultDialer.Dial(serverAddr, nil)
	if err != nil {
		return nil, err
	}
	return client, nil
}
