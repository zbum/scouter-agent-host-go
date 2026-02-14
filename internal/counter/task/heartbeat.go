package task

import (
	"sync"

	"github.com/zbum/scouter-agent-host-go/internal/config"
	"github.com/zbum/scouter-agent-host-go/internal/counter"
	"github.com/zbum/scouter-agent-host-go/internal/netio/data"
	"github.com/zbum/scouter-agent-host-go/internal/netio/tcp"
	"github.com/zbum/scouter-agent-host-go/internal/protocol/pack"
)

type AgentHeartBeat struct {
	mu         sync.Mutex
	subObjects map[string]*pack.ObjectPack
}

func NewAgentHeartBeat() *AgentHeartBeat {
	return &AgentHeartBeat{
		subObjects: make(map[string]*pack.ObjectPack),
	}
}

func (h *AgentHeartBeat) Process(_ *counter.CounterBasket) {
	h.alive()
}

func (h *AgentHeartBeat) alive() {
	p := h.getMainObject()
	data.SendHeartBeat(p)

	// Send sub-objects
	h.mu.Lock()
	subs := make([]*pack.ObjectPack, 0, len(h.subObjects))
	for _, sub := range h.subObjects {
		subs = append(subs, sub)
	}
	h.mu.Unlock()

	for _, sub := range subs {
		data.SendHeartBeat(sub)
	}
}

func (h *AgentHeartBeat) getMainObject() *pack.ObjectPack {
	conf := config.GetInstance()
	p := pack.NewObjectPack()
	p.ObjType = conf.GetObjType()
	p.ObjHash = conf.GetObjHash()
	p.ObjName = conf.GetObjName()
	p.Alive = true
	p.Version = config.AgentVersion

	addr := tcp.GetLocalAddr()
	if addr != "" {
		p.Address = addr
	}

	p.Tags.PutStr("host_name", conf.GetHostName())
	p.Tags.PutStr("_scouter_detected_type_", conf.GetObjType())

	return p
}

func (h *AgentHeartBeat) AddSubObject(name string, p *pack.ObjectPack) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.subObjects[name] = p
}

func (h *AgentHeartBeat) RemoveSubObject(name string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.subObjects, name)
}
