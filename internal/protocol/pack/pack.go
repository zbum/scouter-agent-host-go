package pack

import (
	"fmt"

	"github.com/zbum/scouter-agent-host-go/internal/protocol"
)

const (
	PackTypeMap         = byte(10)
	PackTypeText        = byte(50)
	PackTypePerfCounter = byte(60)
	PackTypeAlert       = byte(70)
	PackTypeObject      = byte(80)
)

type Pack interface {
	GetPackType() byte
	Write(o *protocol.DataOutputX)
	Read(d *protocol.DataInputX) error
}

func CreatePack(typeCode byte) (Pack, error) {
	switch typeCode {
	case PackTypeMap:
		return &MapPack{}, nil
	case PackTypeText:
		return &TextPack{}, nil
	case PackTypePerfCounter:
		return &PerfCounterPack{}, nil
	case PackTypeAlert:
		return &AlertPack{}, nil
	case PackTypeObject:
		return &ObjectPack{}, nil
	default:
		return nil, fmt.Errorf("unknown pack type: %d", typeCode)
	}
}

func WritePack(o *protocol.DataOutputX, p Pack) {
	o.WriteByte(p.GetPackType())
	p.Write(o)
}

func ReadPack(d *protocol.DataInputX) (Pack, error) {
	typeCode, err := d.ReadByte()
	if err != nil {
		return nil, err
	}
	pack, err := CreatePack(typeCode)
	if err != nil {
		return nil, err
	}
	if err := pack.Read(d); err != nil {
		return nil, fmt.Errorf("packType=%d: %w", typeCode, err)
	}
	return pack, nil
}
