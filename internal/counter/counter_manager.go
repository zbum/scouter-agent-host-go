package counter

import (
	"sync"
	"time"

	"github.com/zbum/scouter-agent-host-go/internal/config"
	"github.com/zbum/scouter-agent-host-go/internal/logger"
	"github.com/zbum/scouter-agent-host-go/internal/netio/data"
)

var (
	mgrInstance *CounterManager
	mgrOnce    sync.Once
)

type CounterTask struct {
	Name     string
	Interval time.Duration
	Fn       func(basket *CounterBasket)
	lastRun  time.Time
}

type CounterManager struct {
	mu     sync.Mutex
	tasks  []*CounterTask
	stopCh chan struct{}
}

func GetManager() *CounterManager {
	mgrOnce.Do(func() {
		mgrInstance = &CounterManager{
			tasks:  make([]*CounterTask, 0),
			stopCh: make(chan struct{}),
		}
	})
	return mgrInstance
}

func (m *CounterManager) Register(task *CounterTask) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.tasks = append(m.tasks, task)
}

func (m *CounterManager) Start() {
	go m.run()
}

func (m *CounterManager) run() {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-m.stopCh:
			return
		case now := <-ticker.C:
			conf := config.GetInstance()
			if !conf.CounterEnabled {
				continue
			}

			basket := NewCounterBasket()
			m.mu.Lock()
			for _, task := range m.tasks {
				if now.Sub(task.lastRun) >= task.Interval {
					task.lastRun = now
					func(t *CounterTask) {
						defer func() {
							if r := recover(); r != nil {
								logger.Println("CTR", "counter task panic: "+t.Name)
							}
						}()
						t.Fn(basket)
					}(task)
				}
			}
			m.mu.Unlock()

			packs := basket.GetList()
			if len(packs) > 0 {
				data.SendCounter(packs)
			}
		}
	}
}

func (m *CounterManager) Stop() {
	close(m.stopCh)
}
