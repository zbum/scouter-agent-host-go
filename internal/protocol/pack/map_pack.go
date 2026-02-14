package pack

import (
	"github.com/zbum/scouter-agent-host-go/internal/protocol"
	"github.com/zbum/scouter-agent-host-go/internal/protocol/value"
)

type MapEntry struct {
	Key string
	Val value.Value
}

type MapPack struct {
	Table []MapEntry
}

func NewMapPack() *MapPack {
	return &MapPack{Table: make([]MapEntry, 0)}
}

func (p *MapPack) GetPackType() byte {
	return PackTypeMap
}

func (p *MapPack) Write(o *protocol.DataOutputX) {
	count := int64(len(p.Table))
	o.WriteDecimal(count)
	for _, entry := range p.Table {
		o.WriteText(entry.Key)
		value.WriteValue(o, entry.Val)
	}
}

func (p *MapPack) Read(d *protocol.DataInputX) error {
	count, err := d.ReadDecimal()
	if err != nil {
		return err
	}
	p.Table = make([]MapEntry, count)
	for i := int64(0); i < count; i++ {
		key, err := d.ReadText()
		if err != nil {
			return err
		}
		val, err := value.ReadValue(d)
		if err != nil {
			return err
		}
		p.Table[i] = MapEntry{Key: key, Val: val}
	}
	return nil
}

func (p *MapPack) Put(key string, v value.Value) {
	for i := range p.Table {
		if p.Table[i].Key == key {
			p.Table[i].Val = v
			return
		}
	}
	p.Table = append(p.Table, MapEntry{Key: key, Val: v})
}

func (p *MapPack) Get(key string) value.Value {
	for _, entry := range p.Table {
		if entry.Key == key {
			return entry.Val
		}
	}
	return nil
}

func (p *MapPack) PutStr(key, val string) {
	p.Put(key, value.NewTextValue(val))
}

func (p *MapPack) PutLong(key string, val int64) {
	p.Put(key, value.NewDecimalValue(val))
}

func (p *MapPack) PutFloat(key string, val float32) {
	p.Put(key, value.NewFloatValue(val))
}

func (p *MapPack) GetText(key string) string {
	v := p.Get(key)
	if v == nil {
		return ""
	}
	if tv, ok := v.(*value.TextValue); ok {
		return tv.Value
	}
	return ""
}

func (p *MapPack) GetInt(key string) int32 {
	v := p.Get(key)
	if v == nil {
		return 0
	}
	if dv, ok := v.(*value.DecimalValue); ok {
		return int32(dv.Value)
	}
	return 0
}

func (p *MapPack) GetLong(key string) int64 {
	v := p.Get(key)
	if v == nil {
		return 0
	}
	if dv, ok := v.(*value.DecimalValue); ok {
		return dv.Value
	}
	return 0
}

func (p *MapPack) GetList(key string) *value.ListValue {
	v := p.Get(key)
	if v == nil {
		return nil
	}
	if lv, ok := v.(*value.ListValue); ok {
		return lv
	}
	return nil
}

func (p *MapPack) NewList(key string) *value.ListValue {
	lv := value.NewListValue()
	p.Put(key, lv)
	return lv
}

func (p *MapPack) Size() int {
	return len(p.Table)
}
