package data

import (
	"fmt"
	"net"
	"sync"
	"sync/atomic"

	"github.com/zbum/scouter-agent-host-go/internal/config"
	"github.com/zbum/scouter-agent-host-go/internal/logger"
	"github.com/zbum/scouter-agent-host-go/internal/protocol"
)

var (
	udpInstance *DataUdpAgent
	udpOnce    sync.Once
)

type DataUdpAgent struct {
	mu     sync.Mutex
	conn   *net.UDPConn
	target *net.UDPAddr
	pkid   atomic.Int64
}

func GetUdpAgent() *DataUdpAgent {
	udpOnce.Do(func() {
		udpInstance = &DataUdpAgent{}
		udpInstance.setTarget()
	})
	return udpInstance
}

func (u *DataUdpAgent) setTarget() {
	conf := config.GetInstance()
	addr, err := net.ResolveUDPAddr("udp", fmt.Sprintf("%s:%d", conf.NetCollectorIP, conf.NetCollectorUdpPort))
	if err != nil {
		logger.Println("UDP", "Failed to resolve UDP address: "+err.Error())
		return
	}
	u.target = addr
}

func (u *DataUdpAgent) RefreshTarget() {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.setTarget()
}

func (u *DataUdpAgent) getConnection() (*net.UDPConn, error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.conn != nil {
		return u.conn, nil
	}
	conn, err := net.DialUDP("udp", nil, u.target)
	if err != nil {
		return nil, err
	}
	u.conn = conn
	return conn, nil
}

func (u *DataUdpAgent) Write(data []byte) {
	if u.target == nil {
		return
	}
	conf := config.GetInstance()
	maxBytes := conf.NetUdpPacketMaxBytes

	if len(data)+10 <= maxBytes {
		u.writeSingle(data)
	} else {
		u.writeMTU(data, maxBytes)
	}
}

func (u *DataUdpAgent) writeSingle(data []byte) {
	o := protocol.NewDataOutputXWithSize(len(data) + 10)
	o.WriteInt32(protocol.UDP_CAFE)
	o.Write(data)

	conn, err := u.getConnection()
	if err != nil {
		logger.PrintlnThrottled("UDP", 10, "UDP connection error: "+err.Error())
		return
	}
	conn.Write(o.ToByteArray())
}

func (u *DataUdpAgent) writeMTU(data []byte, maxBytes int) {
	conf := config.GetInstance()
	objHash := conf.GetObjHash()
	pkid := u.pkid.Add(1)
	chunkSize := maxBytes - 20
	total := (len(data) + chunkSize - 1) / chunkSize

	for i := 0; i < total; i++ {
		start := i * chunkSize
		end := start + chunkSize
		if end > len(data) {
			end = len(data)
		}
		chunk := data[start:end]

		o := protocol.NewDataOutputXWithSize(len(chunk) + 20)
		o.WriteInt32(protocol.UDP_CAFE_MTU)
		o.WriteInt32(objHash)
		o.WriteInt64(pkid)
		o.WriteInt16(int16(total))
		o.WriteInt16(int16(i))
		o.WriteBlob(chunk)

		conn, err := u.getConnection()
		if err != nil {
			logger.PrintlnThrottled("UDP", 10, "UDP connection error: "+err.Error())
			return
		}
		conn.Write(o.ToByteArray())
	}
}

func (u *DataUdpAgent) WriteN(packs [][]byte) {
	if u.target == nil || len(packs) == 0 {
		return
	}
	o := protocol.NewDataOutputXWithSize(4096)
	o.WriteInt32(protocol.UDP_CAFE_N)
	o.WriteInt16(int16(len(packs)))
	for _, p := range packs {
		o.Write(p)
	}

	conn, err := u.getConnection()
	if err != nil {
		logger.PrintlnThrottled("UDP", 10, "UDP connection error: "+err.Error())
		return
	}
	conn.Write(o.ToByteArray())
}

func (u *DataUdpAgent) Close() {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.conn != nil {
		u.conn.Close()
		u.conn = nil
	}
}
