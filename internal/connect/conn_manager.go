package connect

import (
	//"gim/pkg/protocol/pb"
	"sync"
)

var ConnsManager = sync.Map{}

// SetConn 存储
func SetConn(uuid string, conn *WsConn) {
	ConnsManager.Store(uuid, conn)
}

// GetConn 获取
func GetConn(uuid string) *WsConn {
	value, ok := ConnsManager.Load(uuid)
	if ok {
		return value.(*WsConn)
	}
	return nil
}

// DeleteConn 删除
func DeleteConn(uuid string) {
	ConnsManager.Delete(uuid)
}

// PushAll 全服推送
//func PushAll(message *pb.Message) {
//	ConnsManager.Range(func(key, value interface{}) bool {
//		conn := value.(*Conn)
//		conn.Send(pb.PackageType_PT_MESSAGE, 0, message, nil)
//		return true
//	})
//}
