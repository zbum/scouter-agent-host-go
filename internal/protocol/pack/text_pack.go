package pack

import (
	"github.com/zbum/scouter-agent-host-go/internal/protocol"
)

type TextPack struct {
	XType string
	Hash  int32
	Text  string
}

func (p *TextPack) GetPackType() byte {
	return PackTypeText
}

func (p *TextPack) Write(o *protocol.DataOutputX) {
	o.WriteText(p.XType)
	o.WriteInt(p.Hash)
	o.WriteText(p.Text)
}

func (p *TextPack) Read(d *protocol.DataInputX) error {
	var err error
	if p.XType, err = d.ReadText(); err != nil {
		return err
	}
	if p.Hash, err = d.ReadInt(); err != nil {
		return err
	}
	if p.Text, err = d.ReadText(); err != nil {
		return err
	}
	return nil
}
