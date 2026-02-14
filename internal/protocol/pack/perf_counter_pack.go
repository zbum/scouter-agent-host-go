package pack

import (
	"github.com/zbum/scouter-agent-host-go/internal/protocol"
	"github.com/zbum/scouter-agent-host-go/internal/protocol/value"
)

const (
	TimeTypeRealTime = byte(1)
	TimeTypeFiveMin  = byte(3)
)

type PerfCounterPack struct {
	Time     int64
	ObjName  string
	TimeType byte
	Data     *value.MapValue
}

func NewPerfCounterPack() *PerfCounterPack {
	return &PerfCounterPack{Data: value.NewMapValue()}
}

func (p *PerfCounterPack) GetPackType() byte {
	return PackTypePerfCounter
}

func (p *PerfCounterPack) Write(o *protocol.DataOutputX) {
	o.WriteLong(p.Time)
	o.WriteText(p.ObjName)
	o.WriteByte(p.TimeType)
	value.WriteValue(o, p.Data)
}

func (p *PerfCounterPack) Read(d *protocol.DataInputX) error {
	var err error
	if p.Time, err = d.ReadLong(); err != nil {
		return err
	}
	if p.ObjName, err = d.ReadText(); err != nil {
		return err
	}
	tt, err := d.ReadByte()
	if err != nil {
		return err
	}
	p.TimeType = tt
	val, err := value.ReadValue(d)
	if err != nil {
		return err
	}
	var ok bool
	if p.Data, ok = val.(*value.MapValue); !ok && val != nil {
		p.Data = value.NewMapValue()
	}
	return nil
}
