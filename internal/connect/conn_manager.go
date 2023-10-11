package connect

import (
	"gitee.com/starlink-world/astro-im/pkg/logger"
	"go.uber.org/zap"
	"hash/maphash"
	"runtime"
	"sync"
)

var Hubs []*Hub
var HashSeed maphash.Seed

type Hub struct {
	connectionIndex int
	register        chan *WsConn
	unregister      chan *WsConn
	// byUserId stores the list of connections for a given userID
	byUserId map[string]*WsConn
	//stop            chan struct{}
}

// newWebHub creates a new Hub.
func newWebHub() *Hub {
	return &Hub{
		register:   make(chan *WsConn),
		unregister: make(chan *WsConn),
		byUserId:   make(map[string]*WsConn),
		//stop:            make(chan struct{}),
	}
}

func (h *Hub) RegisterConn(webConn *WsConn) {
	h.register <- webConn
}

// Unregister unregisters a connection from the hub.
func (h *Hub) Unregister(webConn *WsConn) {
	h.unregister <- webConn
}

func (h *Hub) AddWsConn(wc *WsConn) {
	h.byUserId[wc.Uuid] = wc
}

func (h *Hub) GetWsConn(uuid string) *WsConn {
	return h.byUserId[uuid]
}

func (h *Hub) DeleteWsConn(wc *WsConn) {
	delete(h.byUserId, wc.Uuid)
}

// Start starts the hub.
func (h *Hub) Start() {
	go func() {
		logger.Debug("Hub is starting", zap.Int("index", h.connectionIndex))

		for {
			select {
			case webConn := <-h.register:
				h.AddWsConn(webConn)
			case webConn := <-h.unregister:
				h.DeleteWsConn(webConn)
			}
		}
	}()
}

// HubStart starts all the hubs.
func HubStart() {
	// Total number of hubs is twice the number of CPUs.
	numberOfHubs := runtime.NumCPU() * 2
	logger.Info("Starting websocket hubs", zap.Int("number_of_hubs", numberOfHubs))

	hubs := make([]*Hub, numberOfHubs)

	for i := 0; i < numberOfHubs; i++ {
		hubs[i] = newWebHub()
		hubs[i].connectionIndex = i
		hubs[i].Start()
	}
	// Assigning to the hubs slice without any mutex is fine because it is only assigned once
	// during the start of the program and always read from after that.
	Hubs = hubs
	HashSeed = maphash.MakeSeed()
}

func GetHubForUserId(userID string) *Hub {
	if len(Hubs) == 0 {
		return nil
	}

	var hash maphash.Hash
	hash.SetSeed(HashSeed)
	hash.Write([]byte(userID))
	index := hash.Sum64() % uint64(len(Hubs))

	return Hubs[int(index)]
}

var ConnsManager = sync.Map{}

// SetConn 存储
func SetConn(conn *WsConn) {
	ConnsManager.Store(conn.Uuid, conn)
}

//func SetConn(conn *WsConn) {
//	hub := GetHubForUserId(conn.Uuid)
//	if hub != nil {
//		hub.RegisterConn(conn)
//	}
//}

// GetConn 获取
func GetConn(uuid string) *WsConn {
	value, ok := ConnsManager.Load(uuid)
	if ok {
		return value.(*WsConn)
	}
	return nil
}

//func GetConn(uuid string) *WsConn {
//	hub := GetHubForUserId(uuid)
//	return hub.GetWsConn(uuid)
//}

// DeleteConn 删除
func DeleteConn(conn *WsConn) {
	ConnsManager.Delete(conn.Uuid)
}

//func DeleteConn(conn *WsConn) {
//	hub := GetHubForUserId(conn.Uuid)
//	if hub != nil {
//		hub.DeleteWsConn(conn)
//	}
//}

// PushAll 全服推送
//func PushAll(message *pb.Message) {
//	ConnsManager.Range(func(key, value interface{}) bool {
//		conn := value.(*Conn)
//		conn.Send(pb.PackageType_PT_MESSAGE, 0, message, nil)
//		return true
//	})
//}
