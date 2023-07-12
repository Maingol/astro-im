package util

import (
	"fmt"
	"sync"
	"time"
)

const (
	epoch          int64 = 1526285088000               // 假设我们从2018-05-14 10:31:28开始记录
	workerIDBits   uint8 = 10                          // 工作机器ID长度
	sequenceBits   uint8 = 12                          // 序列号ID长度
	workerIDShift  uint8 = sequenceBits                // workerID左移12位
	timestampShift uint8 = sequenceBits + workerIDBits // 时间戳左移22位
	sequenceMask   int64 = -1 ^ (-1 << sequenceBits)   // 序列号掩码
	maxWorkerID    int64 = -1 ^ (-1 << workerIDBits)   // 最大能够分配的workerID数量
)

type Snowflake struct {
	mu        sync.Mutex
	timestamp int64
	workerID  int64
	sequence  int64
}

func NewSnowflake(workerID int64) (*Snowflake, error) {
	if workerID < 0 || workerID > maxWorkerID {
		return nil, fmt.Errorf("worker ID out of range")
	}

	return &Snowflake{timestamp: 0, workerID: workerID, sequence: 0}, nil
}

func (s *Snowflake) NextID() (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UnixNano()/1e6 - epoch
	if s.timestamp == now {
		s.sequence = (s.sequence + 1) & sequenceMask

		if s.sequence == 0 {
			for now <= s.timestamp {
				now = time.Now().UnixNano()/1e6 - epoch
			}
		}
	} else {
		s.sequence = 0
	}

	if now < s.timestamp {
		return 0, fmt.Errorf("time is moving backwards, waiting until %d", s.timestamp)
	}

	s.timestamp = now

	return (now << timestampShift) | (s.workerID << workerIDShift) | s.sequence, nil
}
