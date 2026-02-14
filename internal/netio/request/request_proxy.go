package request

import (
	"sync"

	"github.com/zbum/scouter-agent-host-go/internal/logger"
	"github.com/zbum/scouter-agent-host-go/internal/protocol"
	"github.com/zbum/scouter-agent-host-go/internal/protocol/pack"
)

var (
	proxyInstance *RequestProxy
	proxyOnce    sync.Once
)

type HandlerFunc func(cmd string, req pack.Pack, din *protocol.DataInputX, dout *protocol.DataOutputX)

type RequestProxy struct {
	mu       sync.RWMutex
	handlers map[string]HandlerFunc
}

func GetProxy() *RequestProxy {
	proxyOnce.Do(func() {
		proxyInstance = &RequestProxy{
			handlers: make(map[string]HandlerFunc),
		}
	})
	return proxyInstance
}

func (p *RequestProxy) Register(cmd string, handler HandlerFunc) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.handlers[cmd] = handler
}

func (p *RequestProxy) Process(cmd string, req pack.Pack, din *protocol.DataInputX, dout *protocol.DataOutputX) {
	p.mu.RLock()
	handler, ok := p.handlers[cmd]
	p.mu.RUnlock()

	if !ok {
		logger.PrintlnThrottled("REQ", 10, "Unknown command: "+cmd)
		return
	}

	defer func() {
		if r := recover(); r != nil {
			logger.Println("REQ", "Handler panic for command: "+cmd)
		}
	}()

	handler(cmd, req, din, dout)
}
