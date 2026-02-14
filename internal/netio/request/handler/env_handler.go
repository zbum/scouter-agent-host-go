package handler

import (
	"os"
	"runtime"
	"strings"

	"github.com/zbum/scouter-agent-host-go/internal/config"
	"github.com/zbum/scouter-agent-host-go/internal/protocol"
	"github.com/zbum/scouter-agent-host-go/internal/protocol/pack"
	"github.com/zbum/scouter-agent-host-go/internal/protocol/value"
)

func HandleObjectEnv(_ string, _ pack.Pack, _ *protocol.DataInputX, dout *protocol.DataOutputX) {
	mp := pack.NewMapPack()

	// System properties equivalent
	mp.PutStr("os.name", runtime.GOOS)
	mp.PutStr("os.arch", runtime.GOARCH)
	mp.PutStr("go.version", runtime.Version())
	mp.PutStr("num.cpu", strings.Repeat("1", runtime.NumCPU()))

	hostname, _ := os.Hostname()
	mp.PutStr("hostname", hostname)

	// Environment variables
	envList := value.NewListValue()
	for _, env := range os.Environ() {
		envList.AddStr(env)
	}
	mp.Put("env", envList)

	pack.WritePack(dout, mp)
}

func HandleSetKubeSeq(_ string, req pack.Pack, _ *protocol.DataInputX, dout *protocol.DataOutputX) {
	conf := config.GetInstance()
	mp, ok := req.(*pack.MapPack)
	if !ok {
		return
	}

	seq := mp.GetInt("seq")
	if seq > 0 {
		conf.KubeSeq = int(seq)
	}

	result := pack.NewMapPack()
	result.PutStr("result", "ok")
	pack.WritePack(dout, result)
}
