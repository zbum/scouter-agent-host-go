package data

import (
	"sync"
	"time"

	"github.com/zbum/scouter-agent-host-go/internal/config"
	"github.com/zbum/scouter-agent-host-go/internal/logger"
	"github.com/zbum/scouter-agent-host-go/internal/protocol"
	"github.com/zbum/scouter-agent-host-go/internal/protocol/pack"
	"github.com/zbum/scouter-agent-host-go/internal/protocol/value"
)

var (
	errorSent   = make(map[int32]bool)
	errorSentMu sync.Mutex
)

func SendCounter(packs []*pack.PerfCounterPack) {
	if len(packs) == 0 {
		return
	}
	conf := config.GetInstance()
	maxBytes := conf.NetUdpPacketMaxBytes

	agent := GetUdpAgent()
	buff := make([][]byte, 0, len(packs))
	buffSize := 0

	for _, p := range packs {
		o := protocol.NewDataOutputX()
		pack.WritePack(o, p)
		data := o.ToByteArray()

		if buffSize+len(data)+10 > maxBytes && len(buff) > 0 {
			agent.WriteN(buff)
			buff = buff[:0]
			buffSize = 0
		}
		buff = append(buff, data)
		buffSize += len(data)
	}

	if len(buff) > 0 {
		agent.WriteN(buff)
	}
}

func SendHeartBeat(p *pack.ObjectPack) {
	o := protocol.NewDataOutputX()
	pack.WritePack(o, p)
	GetUdpAgent().Write(o.ToByteArray())

	conf := config.GetInstance()
	if conf.LogUdpObject {
		logger.Println("HB", "heartbeat: "+p.ObjName)
	}
}

func SendAlert(level byte, title, message string, tags *value.MapValue) {
	conf := config.GetInstance()
	p := pack.NewAlertPack()
	p.Time = time.Now().UnixMilli()
	p.Level = level
	p.ObjType = conf.GetObjType()
	p.ObjHash = conf.GetObjHash()
	p.Title = title
	p.Message = message
	if tags != nil {
		p.Tags = tags
	}

	o := protocol.NewDataOutputX()
	pack.WritePack(o, p)
	GetUdpAgent().Write(o.ToByteArray())
}

func SendError(hash int32, message string) {
	errorSentMu.Lock()
	if errorSent[hash] {
		errorSentMu.Unlock()
		return
	}
	errorSent[hash] = true
	errorSentMu.Unlock()

	p := &pack.TextPack{
		XType: "error",
		Hash:  hash,
		Text:  message,
	}
	o := protocol.NewDataOutputX()
	pack.WritePack(o, p)
	GetUdpAgent().Write(o.ToByteArray())
}

func ResetErrorCache() {
	errorSentMu.Lock()
	defer errorSentMu.Unlock()
	errorSent = make(map[int32]bool)
}
