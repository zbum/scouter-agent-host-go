package tcp

import (
	"sync"
	"time"

	"github.com/zbum/scouter-agent-host-go/internal/config"
	"github.com/zbum/scouter-agent-host-go/internal/logger"
)

var (
	mgrInstance *TcpManager
	mgrOnce    sync.Once
)

type TcpManager struct {
	mu      sync.Mutex
	workers []*TcpWorker
	stopCh  chan struct{}
}

func GetManager() *TcpManager {
	mgrOnce.Do(func() {
		mgrInstance = &TcpManager{
			workers: make([]*TcpWorker, 0),
			stopCh:  make(chan struct{}),
		}
		go mgrInstance.run()
	})
	return mgrInstance
}

func (m *TcpManager) run() {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-m.stopCh:
			return
		case <-ticker.C:
			m.maintain()
		}
	}
}

func (m *TcpManager) maintain() {
	conf := config.GetInstance()
	sessionCount := conf.NetCollectorTcpSessionCount

	m.mu.Lock()
	defer m.mu.Unlock()

	// Remove closed workers
	alive := make([]*TcpWorker, 0, len(m.workers))
	for _, w := range m.workers {
		if !w.IsClosed() {
			alive = append(alive, w)
		}
	}
	m.workers = alive

	// Start new workers if needed
	for len(m.workers) < sessionCount {
		w := NewTcpWorker()
		m.workers = append(m.workers, w)
		go func() {
			defer func() {
				if r := recover(); r != nil {
					logger.Println("TCP", "TcpWorker panic recovered")
				}
			}()
			w.Run()
		}()
	}

	// Remove excess workers
	for len(m.workers) > sessionCount {
		w := m.workers[len(m.workers)-1]
		m.workers = m.workers[:len(m.workers)-1]
		w.Close()
	}
}

func (m *TcpManager) Stop() {
	close(m.stopCh)
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, w := range m.workers {
		w.Close()
	}
	m.workers = nil
}
