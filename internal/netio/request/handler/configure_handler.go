package handler

import (
	"github.com/zbum/scouter-agent-host-go/internal/config"
	"github.com/zbum/scouter-agent-host-go/internal/protocol"
	"github.com/zbum/scouter-agent-host-go/internal/protocol/pack"
	"github.com/zbum/scouter-agent-host-go/internal/protocol/value"
)

func HandleGetConfigure(_ string, _ pack.Pack, _ *protocol.DataInputX, dout *protocol.DataOutputX) {
	conf := config.GetInstance()
	mp := pack.NewMapPack()
	mp.PutStr("config", conf.GetConfigText())

	kvInfo := conf.GetKeyValueInfo()
	kv := value.NewMapValue()
	for k, v := range kvInfo {
		kv.PutStr(k, v)
	}
	mp.Put("kv", kv)

	pack.WritePack(dout, mp)
}

func HandleSetConfigure(_ string, req pack.Pack, _ *protocol.DataInputX, dout *protocol.DataOutputX) {
	conf := config.GetInstance()
	mp, ok := req.(*pack.MapPack)
	if !ok {
		return
	}
	configText := mp.GetText("config")
	if configText != "" {
		conf.SaveConfigText(configText)
	}

	result := pack.NewMapPack()
	result.PutStr("result", "ok")
	pack.WritePack(dout, result)
}

func HandleListConfigure(_ string, _ pack.Pack, _ *protocol.DataInputX, dout *protocol.DataOutputX) {
	conf := config.GetInstance()
	mp := pack.NewMapPack()

	kvInfo := conf.GetKeyValueInfo()
	keys := value.NewListValue()
	values := value.NewListValue()
	defaults := value.NewListValue()

	for k, v := range kvInfo {
		keys.AddStr(k)
		values.AddStr(v)
		defaults.AddStr("")
	}

	mp.Put("key", keys)
	mp.Put("value", values)
	mp.Put("default", defaults)

	pack.WritePack(dout, mp)
}

func HandleConfigureDesc(_ string, _ pack.Pack, _ *protocol.DataInputX, dout *protocol.DataOutputX) {
	mp := pack.NewMapPack()
	mp.PutStr("desc", "Scouter Host Agent Configuration")
	pack.WritePack(dout, mp)
}

func HandleConfigureValueType(_ string, _ pack.Pack, _ *protocol.DataInputX, dout *protocol.DataOutputX) {
	mp := pack.NewMapPack()
	pack.WritePack(dout, mp)
}
