package handler

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/shirou/gopsutil/v4/process"

	"github.com/zbum/scouter-agent-host-go/internal/protocol"
	"github.com/zbum/scouter-agent-host-go/internal/protocol/pack"
)

type processInfo struct {
	pid      int32
	user     string
	cpu      float64
	mem      uint64
	start    int64
	name     string
}

func HandleHostTop(_ string, _ pack.Pack, _ *protocol.DataInputX, dout *protocol.DataOutputX) {
	ctx := context.Background()

	procs, err := process.ProcessesWithContext(ctx)
	if err != nil {
		mp := pack.NewMapPack()
		mp.PutStr("error", err.Error())
		pack.WritePack(dout, mp)
		return
	}

	// Collect process info
	infos := make([]processInfo, 0, len(procs))
	for _, p := range procs {
		cpuPct, err := p.CPUPercentWithContext(ctx)
		if err != nil {
			continue
		}

		memInfo, err := p.MemoryInfoWithContext(ctx)
		var rss uint64
		if err == nil && memInfo != nil {
			rss = memInfo.RSS
		}

		name, _ := p.NameWithContext(ctx)
		user, _ := p.UsernameWithContext(ctx)
		createTime, _ := p.CreateTimeWithContext(ctx)

		infos = append(infos, processInfo{
			pid:   p.Pid,
			user:  user,
			cpu:   cpuPct,
			mem:   rss,
			start: createTime,
			name:  name,
		})
	}

	// Sort by CPU descending
	sort.Slice(infos, func(i, j int) bool {
		return infos[i].cpu > infos[j].cpu
	})

	// Build response
	mp := pack.NewMapPack()
	pidList := mp.NewList("PID")
	userList := mp.NewList("USER")
	cpuList := mp.NewList("CPU")
	memList := mp.NewList("MEM")
	timeList := mp.NewList("TIME")
	nameList := mp.NewList("NAME")

	for _, info := range infos {
		pidList.AddLong(int64(info.pid))
		userList.AddStr(info.user)
		cpuList.AddStr(fmt.Sprintf("%.1f", info.cpu))
		memList.AddLong(int64(info.mem))
		if info.start > 0 {
			timeList.AddStr(time.UnixMilli(info.start).Format("15:04:05"))
		} else {
			timeList.AddStr("")
		}
		nameList.AddStr(info.name)
	}

	pack.WritePack(dout, mp)
}
