package value

import "github.com/zbum/scouter-agent-host-go/internal/protocol"

type NullValue struct{}

func (v *NullValue) GetValueType() byte {
	return TYPE_NULL
}

func (v *NullValue) Write(o *protocol.DataOutputX) {
}

func (v *NullValue) Read(d *protocol.DataInputX) error {
	return nil
}
