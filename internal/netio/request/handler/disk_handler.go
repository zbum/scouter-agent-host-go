package handler

import (
	"context"
	"fmt"

	"github.com/shirou/gopsutil/v4/disk"

	"github.com/zbum/scouter-agent-host-go/internal/config"
	"github.com/zbum/scouter-agent-host-go/internal/protocol"
	"github.com/zbum/scouter-agent-host-go/internal/protocol/pack"
)

func HandleHostDiskUsage(_ string, _ pack.Pack, _ *protocol.DataInputX, dout *protocol.DataOutputX) {
	conf := config.GetInstance()
	ctx := context.Background()

	partitions, err := disk.PartitionsWithContext(ctx, false)
	if err != nil {
		mp := pack.NewMapPack()
		mp.PutStr("error", err.Error())
		pack.WritePack(dout, mp)
		return
	}

	mp := pack.NewMapPack()
	deviceList := mp.NewList("Device")
	totalList := mp.NewList("Total")
	usedList := mp.NewList("Used")
	freeList := mp.NewList("Free")
	pctList := mp.NewList("Pct")
	typeList := mp.NewList("Type")
	mountList := mp.NewList("Mount")

	for _, p := range partitions {
		usage, err := disk.UsageWithContext(ctx, p.Mountpoint)
		if err != nil {
			continue
		}

		// Skip ignored mounts
		skip := false
		for _, ignore := range conf.DiskIgnoreNames {
			if p.Mountpoint == ignore {
				skip = true
				break
			}
		}
		if skip {
			continue
		}

		totalGB := int64(usage.Total / 1024 / 1024 / 1024)
		if totalGB > conf.DiskIgnoreSizeGb {
			continue
		}

		deviceList.AddStr(p.Device)
		totalList.AddLong(int64(usage.Total / 1024))
		usedList.AddLong(int64(usage.Used / 1024))
		freeList.AddLong(int64(usage.Free / 1024))
		pctList.AddStr(fmt.Sprintf("%.1f%%", usage.UsedPercent))
		typeList.AddStr(p.Fstype)
		mountList.AddStr(p.Mountpoint)
	}

	pack.WritePack(dout, mp)
}
