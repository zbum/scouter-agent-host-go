package value

import (
	"fmt"
	"reflect"

	"github.com/zbum/scouter-agent-host-go/internal/protocol"
)

const (
	TYPE_NULL           byte = 0
	TYPE_BOOLEAN        byte = 10
	TYPE_DECIMAL        byte = 20
	TYPE_FLOAT          byte = 30
	TYPE_DOUBLE         byte = 40
	TYPE_TEXT           byte = 50
	TYPE_TEXT_HASH      byte = 51
	TYPE_BLOB           byte = 60
	TYPE_LIST           byte = 70
	TYPE_ARRAY_INT      byte = 71
	TYPE_ARRAY_FLOAT    byte = 72
	TYPE_ARRAY_TEXT     byte = 73
	TYPE_ARRAY_LONG     byte = 74
	TYPE_MAP            byte = 80
)

type Value interface {
	GetValueType() byte
	Write(o *protocol.DataOutputX)
	Read(d *protocol.DataInputX) error
}

func CreateValue(typeCode byte) (Value, error) {
	switch typeCode {
	case TYPE_NULL:
		return &NullValue{}, nil
	case TYPE_BOOLEAN:
		return &BooleanValue{}, nil
	case TYPE_DECIMAL:
		return &DecimalValue{}, nil
	case TYPE_FLOAT:
		return &FloatValue{}, nil
	case TYPE_DOUBLE:
		return &DoubleValue{}, nil
	case TYPE_TEXT:
		return &TextValue{}, nil
	case TYPE_BLOB:
		return &BlobValue{}, nil
	case TYPE_LIST:
		return &ListValue{}, nil
	case TYPE_MAP:
		return &MapValue{}, nil
	default:
		return nil, fmt.Errorf("unknown value type code: %d", typeCode)
	}
}

func WriteValue(o *protocol.DataOutputX, v Value) {
	if v == nil || (reflect.ValueOf(v).Kind() == reflect.Ptr && reflect.ValueOf(v).IsNil()) {
		v = &NullValue{}
	}
	o.WriteByte(v.GetValueType())
	v.Write(o)
}

func ReadValue(d *protocol.DataInputX) (Value, error) {
	typeByte, err := d.ReadByte()
	if err != nil {
		return nil, err
	}
	v, err := CreateValue(typeByte)
	if err != nil {
		return nil, err
	}
	err = v.Read(d)
	return v, err
}
