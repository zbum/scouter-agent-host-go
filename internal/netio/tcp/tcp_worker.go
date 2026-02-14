package tcp

import (
	"bufio"
	"fmt"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"github.com/zbum/scouter-agent-host-go/internal/config"
	"github.com/zbum/scouter-agent-host-go/internal/logger"
	"github.com/zbum/scouter-agent-host-go/internal/netio/request"
	"github.com/zbum/scouter-agent-host-go/internal/protocol"
	"github.com/zbum/scouter-agent-host-go/internal/protocol/pack"
)

var (
	LocalAddr   string
	localAddrMu sync.Mutex
)

type TcpWorker struct {
	conn   net.Conn
	closed atomic.Bool
}

func NewTcpWorker() *TcpWorker {
	return &TcpWorker{}
}

func (w *TcpWorker) IsClosed() bool {
	return w.closed.Load()
}

func (w *TcpWorker) Close() {
	w.closed.Store(true)
	if w.conn != nil {
		w.conn.Close()
	}
}

func (w *TcpWorker) Run() {
	for !w.closed.Load() {
		if err := w.process(); err != nil {
			logger.PrintlnThrottled("TCP", 10, "TCP worker error: "+err.Error())
			time.Sleep(1 * time.Second)
		}
	}
}

func (w *TcpWorker) process() error {
	conf := config.GetInstance()
	addr := fmt.Sprintf("%s:%d", conf.NetCollectorIP, conf.NetCollectorTcpPort)

	conn, err := net.DialTimeout("tcp", addr, time.Duration(conf.NetCollectorTcpConnectionTimeoutMs)*time.Millisecond)
	if err != nil {
		return fmt.Errorf("connect failed: %w", err)
	}
	w.conn = conn
	defer func() {
		conn.Close()
		w.conn = nil
	}()

	// Discover local address
	if localAddr := conn.LocalAddr().(*net.TCPAddr); localAddr != nil {
		localAddrMu.Lock()
		LocalAddr = localAddr.IP.String()
		localAddrMu.Unlock()
	}

	reader := bufio.NewReader(conn)
	writer := bufio.NewWriter(conn)

	objHash := conf.GetObjHash()

	// Send handshake: TCP_AGENT + objHash
	dout := protocol.NewDataOutputXStream(writer)
	protocol.WriteTcpMagic(dout, protocol.TCP_AGENT)
	dout.WriteInt32(objHash)
	if err := dout.Flush(); err != nil {
		return fmt.Errorf("handshake write failed: %w", err)
	}

	din := protocol.NewDataInputXStream(reader)

	for !w.closed.Load() {
		// Check if objHash changed
		currentHash := conf.GetObjHash()
		if currentHash != objHash {
			return nil
		}

		conn.SetReadDeadline(time.Now().Add(time.Duration(conf.NetCollectorTcpSoTimeoutMs) * time.Millisecond))

		// Read command
		cmd, err := din.ReadText()
		if err != nil {
			return fmt.Errorf("read command failed: %w", err)
		}

		// Read request pack
		reqPack, err := pack.ReadPack(din)
		if err != nil {
			return fmt.Errorf("read pack failed: %w", err)
		}

		if cmd == protocol.KEEP_ALIVE {
			// Respond to keepalive
			dout.WriteByte(protocol.FLAG_NO_NEXT)
			if err := dout.Flush(); err != nil {
				return fmt.Errorf("keepalive response failed: %w", err)
			}
			continue
		}

		// Dispatch to request handler
		respOut := protocol.NewDataOutputX()
		request.GetProxy().Process(cmd, reqPack, din, respOut)

		respData := respOut.ToByteArray()
		if len(respData) > 0 {
			dout.WriteByte(protocol.FLAG_HAS_NEXT)
			dout.WriteShortBytes(respData)
		}
		dout.WriteByte(protocol.FLAG_NO_NEXT)
		if err := dout.Flush(); err != nil {
			return fmt.Errorf("response write failed: %w", err)
		}
	}
	return nil
}

func GetLocalAddr() string {
	localAddrMu.Lock()
	defer localAddrMu.Unlock()
	return LocalAddr
}
