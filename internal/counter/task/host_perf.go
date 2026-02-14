package task

import (
	"context"
	"fmt"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/mem"
	gnet "github.com/shirou/gopsutil/v4/net"

	"github.com/zbum/scouter-agent-host-go/internal/config"
	"github.com/zbum/scouter-agent-host-go/internal/counter"
	"github.com/zbum/scouter-agent-host-go/internal/counter/meter"
	"github.com/zbum/scouter-agent-host-go/internal/logger"
	"github.com/zbum/scouter-agent-host-go/internal/netio/data"
	"github.com/zbum/scouter-agent-host-go/internal/protocol/pack"
	"github.com/zbum/scouter-agent-host-go/internal/protocol/value"
)

type HostPerf struct {
	cpuMeter *meter.MeterResource
	lastDisk time.Time

	// CPU alert
	cpuWarningCount int
	cpuFatalCount   int
	lastCpuAlert    time.Time

	// Memory alert
	lastMemAlert time.Time

	// Network stats
	prevNetIn  uint64
	prevNetOut uint64

	// Netstat
	lastNetstat time.Time
}

func NewHostPerf() *HostPerf {
	return &HostPerf{
		cpuMeter: meter.NewMeterResource(),
	}
}

func (h *HostPerf) Process(basket *counter.CounterBasket) {
	h.collectCpuMemSwap(basket)
	h.collectNetstat(basket)
	h.checkDiskAlert()
}

func (h *HostPerf) collectCpuMemSwap(basket *counter.CounterBasket) {
	conf := config.GetInstance()
	ctx := context.Background()

	// CPU
	cpuPercents, err := cpu.PercentWithContext(ctx, 0, false)
	if err == nil && len(cpuPercents) > 0 {
		totalCpu := cpuPercents[0]
		h.cpuMeter.Add(totalCpu)
		avgCpu := h.cpuMeter.GetAvg(conf.CpuValueAvgSec)

		rtPack := basket.GetDefaultPack(pack.TimeTypeRealTime)
		rtPack.Data.PutFloat("Cpu", float32(avgCpu))

		fmPack := basket.GetDefaultPack(pack.TimeTypeFiveMin)
		fmPack.Data.PutFloat("Cpu", float32(avgCpu))

		// CPU times for sys/user breakdown
		times, err := cpu.TimesWithContext(ctx, false)
		if err == nil && len(times) > 0 {
			total := times[0].User + times[0].System + times[0].Idle + times[0].Nice +
				times[0].Iowait + times[0].Irq + times[0].Softirq + times[0].Steal
			if total > 0 {
				sysCpu := (times[0].System / total) * 100
				userCpu := (times[0].User / total) * 100
				rtPack.Data.PutFloat("SysCpu", float32(sysCpu))
				rtPack.Data.PutFloat("UserCpu", float32(userCpu))
				fmPack.Data.PutFloat("SysCpu", float32(sysCpu))
				fmPack.Data.PutFloat("UserCpu", float32(userCpu))
			}
		}

		h.alertCpu(avgCpu)
	}

	// Memory
	vmem, err := mem.VirtualMemoryWithContext(ctx)
	if err == nil {
		memPct := float32(vmem.UsedPercent)
		totalMB := int64(vmem.Total / 1024 / 1024)
		usedMB := int64(vmem.Used / 1024 / 1024)
		availMB := int64(vmem.Available / 1024 / 1024)

		rtPack := basket.GetDefaultPack(pack.TimeTypeRealTime)
		rtPack.Data.PutFloat("Mem", memPct)
		rtPack.Data.PutLong("MemT", totalMB)
		rtPack.Data.PutLong("MemU", usedMB)
		rtPack.Data.PutLong("MemA", availMB)

		fmPack := basket.GetDefaultPack(pack.TimeTypeFiveMin)
		fmPack.Data.PutFloat("Mem", memPct)
		fmPack.Data.PutLong("MemT", totalMB)
		fmPack.Data.PutLong("MemU", usedMB)
		fmPack.Data.PutLong("MemA", availMB)

		h.alertMem(float64(memPct))
	}

	// Swap
	swap, err := mem.SwapMemoryWithContext(ctx)
	if err == nil {
		swapPct := float32(swap.UsedPercent)
		swapTotalMB := int64(swap.Total / 1024 / 1024)
		swapUsedMB := int64(swap.Used / 1024 / 1024)

		rtPack := basket.GetDefaultPack(pack.TimeTypeRealTime)
		rtPack.Data.PutFloat("Swap", swapPct)
		rtPack.Data.PutLong("SwapT", swapTotalMB)
		rtPack.Data.PutLong("SwapU", swapUsedMB)

		fmPack := basket.GetDefaultPack(pack.TimeTypeFiveMin)
		fmPack.Data.PutFloat("Swap", swapPct)
		fmPack.Data.PutLong("SwapT", swapTotalMB)
		fmPack.Data.PutLong("SwapU", swapUsedMB)
	}

	// Network throughput
	netStats, err := gnet.IOCountersWithContext(ctx, false)
	if err == nil && len(netStats) > 0 {
		totalIn := netStats[0].BytesRecv
		totalOut := netStats[0].BytesSent

		if h.prevNetIn > 0 {
			deltaIn := int64(totalIn - h.prevNetIn)
			deltaOut := int64(totalOut - h.prevNetOut)

			rtPack := basket.GetDefaultPack(pack.TimeTypeRealTime)
			rtPack.Data.PutLong("NetInBound", deltaIn)
			rtPack.Data.PutLong("NetOutBound", deltaOut)

			fmPack := basket.GetDefaultPack(pack.TimeTypeFiveMin)
			fmPack.Data.PutLong("NetInBound", deltaIn)
			fmPack.Data.PutLong("NetOutBound", deltaOut)
		}
		h.prevNetIn = totalIn
		h.prevNetOut = totalOut
	}
}

func (h *HostPerf) collectNetstat(basket *counter.CounterBasket) {
	conf := config.GetInstance()
	if !conf.CounterNetstatEnabled {
		return
	}
	if time.Since(h.lastNetstat) < 10*time.Second {
		return
	}
	h.lastNetstat = time.Now()

	ctx := context.Background()
	conns, err := gnet.ConnectionsWithContext(ctx, "tcp")
	if err != nil {
		return
	}

	var synSent, synRecv, established, finWait, timeWait, closeWait int64
	for _, c := range conns {
		switch c.Status {
		case "SYN_SENT":
			synSent++
		case "SYN_RECV":
			synRecv++
		case "ESTABLISHED":
			established++
		case "FIN_WAIT1", "FIN_WAIT2":
			finWait++
		case "TIME_WAIT":
			timeWait++
		case "CLOSE_WAIT":
			closeWait++
		}
	}

	rtPack := basket.GetDefaultPack(pack.TimeTypeRealTime)
	rtPack.Data.PutLong("TcpStatSynSent", synSent)
	rtPack.Data.PutLong("TcpStatSynReceive", synRecv)
	rtPack.Data.PutLong("TcpStatEST", established)
	rtPack.Data.PutLong("TcpStatFIN", finWait)
	rtPack.Data.PutLong("TcpStatTIM", timeWait)
	rtPack.Data.PutLong("TcpStatCLS", closeWait)
}

func (h *HostPerf) alertCpu(cpuPct float64) {
	conf := config.GetInstance()
	if !conf.CpuAlertEnabled {
		return
	}
	if time.Since(h.lastCpuAlert) < time.Duration(conf.CpuAlertIntervalMs)*time.Millisecond {
		return
	}

	if cpuPct >= float64(conf.CpuFatalPct) {
		h.cpuFatalCount++
		h.cpuWarningCount = 0
		if h.cpuFatalCount >= conf.CpuFatalHistory {
			h.lastCpuAlert = time.Now()
			h.cpuFatalCount = 0
			data.SendAlert(pack.AlertLevelFatal, "FATAL_CPU_HIGH",
				fmt.Sprintf("CPU usage %.1f%% exceeds fatal threshold %d%%", cpuPct, conf.CpuFatalPct), nil)
		}
	} else if cpuPct >= float64(conf.CpuWarningPct) {
		h.cpuWarningCount++
		h.cpuFatalCount = 0
		if h.cpuWarningCount >= conf.CpuWarningHistory {
			h.lastCpuAlert = time.Now()
			h.cpuWarningCount = 0
			data.SendAlert(pack.AlertLevelWarn, "WARNING_CPU_HIGH",
				fmt.Sprintf("CPU usage %.1f%% exceeds warning threshold %d%%", cpuPct, conf.CpuWarningPct), nil)
		}
	} else {
		h.cpuWarningCount = 0
		h.cpuFatalCount = 0
	}
}

func (h *HostPerf) alertMem(memPct float64) {
	conf := config.GetInstance()
	if !conf.MemAlertEnabled {
		return
	}
	if time.Since(h.lastMemAlert) < time.Duration(conf.MemAlertIntervalMs)*time.Millisecond {
		return
	}

	if memPct >= float64(conf.MemFatalPct) {
		h.lastMemAlert = time.Now()
		data.SendAlert(pack.AlertLevelFatal, "FATAL_MEMORY_HIGH",
			fmt.Sprintf("Memory usage %.1f%% exceeds fatal threshold %d%%", memPct, conf.MemFatalPct), nil)
	} else if memPct >= float64(conf.MemWarningPct) {
		h.lastMemAlert = time.Now()
		data.SendAlert(pack.AlertLevelWarn, "WARNING_MEMORY_HIGH",
			fmt.Sprintf("Memory usage %.1f%% exceeds warning threshold %d%%", memPct, conf.MemWarningPct), nil)
	}
}

func (h *HostPerf) checkDiskAlert() {
	if time.Since(h.lastDisk) < time.Hour {
		return
	}
	h.lastDisk = time.Now()

	conf := config.GetInstance()
	if !conf.DiskAlertEnabled {
		return
	}

	ctx := context.Background()
	partitions, err := disk.PartitionsWithContext(ctx, false)
	if err != nil {
		logger.PrintlnThrottled("DISK", 60, "Failed to get disk partitions: "+err.Error())
		return
	}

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

		pct := usage.UsedPercent
		if pct >= float64(conf.DiskFatalPct) {
			data.SendAlert(pack.AlertLevelFatal, "FATAL_DISK_USAGE",
				fmt.Sprintf("Disk %s usage %.1f%% (mount: %s)", p.Device, pct, p.Mountpoint),
				&value.MapValue{})
		} else if pct >= float64(conf.DiskWarningPct) {
			data.SendAlert(pack.AlertLevelWarn, "WARNING_DISK_USAGE",
				fmt.Sprintf("Disk %s usage %.1f%% (mount: %s)", p.Device, pct, p.Mountpoint),
				&value.MapValue{})
		}
	}
}
