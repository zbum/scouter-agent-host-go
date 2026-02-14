package value

import "github.com/zbum/scouter-agent-host-go/internal/protocol"

type ListValue struct {
	Value []Value
}

func NewListValue() *ListValue {
	return &ListValue{Value: make([]Value, 0)}
}

func (v *ListValue) GetValueType() byte {
	return TYPE_LIST
}

func (v *ListValue) Write(o *protocol.DataOutputX) {
	if v.Value == nil {
		o.WriteDecimal(0)
	} else {
		o.WriteDecimal(int64(len(v.Value)))
		for _, element := range v.Value {
			WriteValue(o, element)
		}
	}
}

func (v *ListValue) Read(d *protocol.DataInputX) error {
	count, err := d.ReadDecimal()
	if err != nil {
		return err
	}
	v.Value = make([]Value, count)
	for i := int64(0); i < count; i++ {
		element, err := ReadValue(d)
		if err != nil {
			return err
		}
		v.Value[i] = element
	}
	return nil
}

func (v *ListValue) AddStr(s string) {
	v.Value = append(v.Value, NewTextValue(s))
}

func (v *ListValue) AddLong(n int64) {
	v.Value = append(v.Value, NewDecimalValue(n))
}

func (v *ListValue) AddFloat(f float32) {
	v.Value = append(v.Value, NewFloatValue(f))
}

func (v *ListValue) AddDouble(f float64) {
	v.Value = append(v.Value, NewDoubleValue(f))
}
