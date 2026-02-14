package protocol

import "encoding/binary"

const (
	CAFE_LENGTH = 4

	UDP_CAFE     int32 = 0x43414645
	UDP_CAFE_N   int32 = 0x4341464e
	UDP_CAFE_MTU int32 = 0x4341464d

	TCP_AGENT     uint32 = 0xCAFE1001
	TCP_AGENT_V2  uint32 = 0xCAFE1002
	TCP_AGENT_REQ uint32 = 0xCAFE1011
	TCP_CLIENT    uint32 = 0xCAFE2001
	TCP_SHUTDOWN  uint32 = 0xCAFE1999
)

func WriteTcpMagic(o *DataOutputX, magic uint32) {
	b := make([]byte, 4)
	binary.BigEndian.PutUint32(b, magic)
	o.Write(b)
}
