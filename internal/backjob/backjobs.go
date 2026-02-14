package backjob

import (
	"sync"
	"time"

	"github.com/zbum/scouter-agent-host-go/internal/logger"
)

var (
	instance *BackJobs
	once     sync.Once
)

type jobEntry struct {
	interval time.Duration
	fn       func()
	lastRun  time.Time
}

type BackJobs struct {
	mu     sync.Mutex
	jobs   map[string]*jobEntry
	stopCh chan struct{}
}

func GetInstance() *BackJobs {
	once.Do(func() {
		instance = &BackJobs{
			jobs:   make(map[string]*jobEntry),
			stopCh: make(chan struct{}),
		}
		go instance.run()
	})
	return instance
}

func (b *BackJobs) Put(id string, intervalMs int, fn func()) {
	if intervalMs < 1000 {
		intervalMs = 1000
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.jobs[id] = &jobEntry{
		interval: time.Duration(intervalMs) * time.Millisecond,
		fn:       fn,
		lastRun:  time.Time{},
	}
}

func (b *BackJobs) Remove(id string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.jobs, id)
}

func (b *BackJobs) run() {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-b.stopCh:
			return
		case now := <-ticker.C:
			b.mu.Lock()
			for id, job := range b.jobs {
				if now.Sub(job.lastRun) >= job.interval {
					job.lastRun = now
					fn := job.fn
					go func(jobID string) {
						defer func() {
							if r := recover(); r != nil {
								logger.Println("BackJobs", "job panic: "+jobID)
							}
						}()
						fn()
					}(id)
				}
			}
			b.mu.Unlock()
		}
	}
}

func (b *BackJobs) Shutdown() {
	close(b.stopCh)
}
