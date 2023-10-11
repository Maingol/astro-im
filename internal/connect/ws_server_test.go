package connect

import (
	"fmt"
	uuidpkg "github.com/google/uuid"
	"github.com/gorilla/websocket"
	"math/rand"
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
// 把该单元测试放到服务器运行，可以测出真实的连接数。本地测试会出现io超时情况。
// CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go test -c ./ws_server_test.go
// rsync -avP ./connect.test  ubuntu@54.89.254.247:/home/ubuntu/api-service/astroim
func TestWSServerCapacity(t *testing.T) {
	// 创建并启动大量WebSocket客户端连接
	batch := 100000 // 调整此数以测试不同的连接数量
	successNum := int32(0)
	wg := sync.WaitGroup{}
	wg.Add(batch)
	numOneBatch := 1
	clients := make([]*websocket.Conn, 0, batch*numOneBatch) // 用于存储所有WebSocket客户端

	for i := 0; i < batch; i++ {
		//time.Sleep(time.Millisecond * 20)
		go func(index int, wg *sync.WaitGroup) {
			time.Sleep(time.Duration(rand.Intn(30)) * time.Second)
			defer wg.Done()
			// 创建WebSocket客户端连接
			for j := 0; j < numOneBatch; j++ {
				client, err := createWebSocketClient()
				if err != nil {
					fmt.Println("err:", err)
					continue
					//
					//if strings.Contains(err.Error(), "can't assign") {
					//	for _, c := range clients {
					//		if c != nil {
					//			c.Close()
					//		}
					//	}
					//	os.Exit(1)
					//} else {
					//	j--
					//	continue
					//}

				}
				clients = append(clients, client) // 将客户端添加到切片中，以便稍后关闭

				atomic.AddInt32(&successNum, 1)
				//if j%50 == 0 {
				//	time.Sleep(time.Millisecond * 500)
				//}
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
	//serverAddr := fmt.Sprintf("ws://192.168.31.184:28108/connect?uuid=%s&token=123&source=app", uuid)
	serverAddr := fmt.Sprintf("ws://54.89.254.247:9395/connect?uuid=%s&token=123&source=app", uuid)
	client, _, err := websocket.DefaultDialer.Dial(serverAddr, nil)
	if err != nil {
		return nil, err
	}
	return client, nil
}
