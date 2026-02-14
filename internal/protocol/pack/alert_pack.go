package pack

import (
	"github.com/zbum/scouter-agent-host-go/internal/protocol"
	"github.com/zbum/scouter-agent-host-go/internal/protocol/value"
)

const (
	AlertLevelInfo    = byte(0)
	AlertLevelWarn    = byte(1)
	AlertLevelError   = byte(2)
	AlertLevelFatal   = byte(3)
)

type AlertPack struct {
	Time    int64
	Level   byte
	ObjType string
	ObjHash int32
	Title   string
	Message string
	Tags    *value.MapValue
}

func NewAlertPack() *AlertPack {
	return &AlertPack{Tags: value.NewMapValue()}
}

func (p *AlertPack) GetPackType() byte {
	return PackTypeAlert
}

func (p *AlertPack) Write(o *protocol.DataOutputX) {
	o.WriteLong(p.Time)
	o.WriteByte(p.Level)
	o.WriteText(p.ObjType)
	o.WriteInt(p.ObjHash)
	o.WriteText(p.Title)
	o.WriteText(p.Message)
	tags := p.Tags
	if tags == nil {
		tags = value.NewMapValue()
	}
	value.WriteValue(o, tags)
}

func (p *AlertPack) Read(d *protocol.DataInputX) error {
	var err error
	if p.Time, err = d.ReadLong(); err != nil {
		return err
	}
	if p.Level, err = d.ReadByte(); err != nil {
		return err
	}
	if p.ObjType, err = d.ReadText(); err != nil {
		return err
	}
	if p.ObjHash, err = d.ReadInt(); err != nil {
		return err
	}
	if p.Title, err = d.ReadText(); err != nil {
		return err
	}
	if p.Message, err = d.ReadText(); err != nil {
		return err
	}
	val, err := value.ReadValue(d)
	if err != nil {
		return err
	}
	var ok bool
	if p.Tags, ok = val.(*value.MapValue); !ok && val != nil {
		p.Tags = value.NewMapValue()
	}
	return nil
}
