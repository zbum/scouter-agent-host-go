package counter

import (
	"time"

	"github.com/zbum/scouter-agent-host-go/internal/config"
	"github.com/zbum/scouter-agent-host-go/internal/protocol/pack"
	"github.com/zbum/scouter-agent-host-go/internal/protocol/value"
)

type basketKey struct {
	objName  string
	timeType byte
}

type CounterBasket struct {
	packs map[basketKey]*pack.PerfCounterPack
}

func NewCounterBasket() *CounterBasket {
	return &CounterBasket{
		packs: make(map[basketKey]*pack.PerfCounterPack),
	}
}

func (b *CounterBasket) GetPack(objName string, timeType byte) *pack.PerfCounterPack {
	key := basketKey{objName: objName, timeType: timeType}
	if p, ok := b.packs[key]; ok {
		return p
	}
	p := &pack.PerfCounterPack{
		Time:     time.Now().UnixMilli(),
		ObjName:  objName,
		TimeType: timeType,
		Data:     value.NewMapValue(),
	}
	b.packs[key] = p
	return p
}

func (b *CounterBasket) GetDefaultPack(timeType byte) *pack.PerfCounterPack {
	conf := config.GetInstance()
	return b.GetPack(conf.GetObjName(), timeType)
}

func (b *CounterBasket) GetList() []*pack.PerfCounterPack {
	result := make([]*pack.PerfCounterPack, 0, len(b.packs))
	for _, p := range b.packs {
		result = append(result, p)
	}
	return result
}
