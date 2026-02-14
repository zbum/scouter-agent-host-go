package task

import (
	"context"
	"sync"

	"github.com/shirou/gopsutil/v4/disk"
	gnet "github.com/shirou/gopsutil/v4/net"

	"github.com/zbum/scouter-agent-host-go/internal/counter"
	"github.com/zbum/scouter-agent-host-go/internal/protocol/pack"
)

type HostNetDiskPerf struct {
	mu sync.Mutex

	// Network per-interface previous values
	prevRxBytes map[string]uint64
	prevTxBytes map[string]uint64

	// Disk previous values
	prevDiskRead  map[string]uint64
	prevDiskWrite map[string]uint64

	// Totals (exposed via getters)
	rxTotalBytesPerSec    float64
	txTotalBytesPerSec    float64
	readTotalBytesPerSec  float64
	writeTotalBytesPerSec float64
}

func NewHostNetDiskPerf() *HostNetDiskPerf {
	return &HostNetDiskPerf{
		prevRxBytes:  make(map[string]uint64),
		prevTxBytes:  make(map[string]uint64),
		prevDiskRead: make(map[string]uint64),
		prevDiskWrite: make(map[string]uint64),
	}
}

func (h *HostNetDiskPerf) Process(basket *counter.CounterBasket) {
	h.collectNetUsage(basket)
	h.collectDiskIO(basket)
}

func (h *HostNetDiskPerf) collectNetUsage(basket *counter.CounterBasket) {
	ctx := context.Background()
	counters, err := gnet.IOCountersWithContext(ctx, true)
	if err != nil {
		return
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	var totalRx, totalTx float64
	for _, c := range counters {
		if c.Name == "lo" || c.Name == "lo0" {
			continue
		}
		if prev, ok := h.prevRxBytes[c.Name]; ok {
			rxDelta := float64(c.BytesRecv-prev) / 10.0
			txDelta := float64(c.BytesSent-h.prevTxBytes[c.Name]) / 10.0
			totalRx += rxDelta
			totalTx += txDelta
		}
		h.prevRxBytes[c.Name] = c.BytesRecv
		h.prevTxBytes[c.Name] = c.BytesSent
	}

	h.rxTotalBytesPerSec = totalRx
	h.txTotalBytesPerSec = totalTx

	rtPack := basket.GetDefaultPack(pack.TimeTypeRealTime)
	rtPack.Data.PutFloat("NetRxBytes", float32(totalRx))
	rtPack.Data.PutFloat("NetTxBytes", float32(totalTx))
}

func (h *HostNetDiskPerf) collectDiskIO(basket *counter.CounterBasket) {
	ctx := context.Background()
	ioCounters, err := disk.IOCountersWithContext(ctx)
	if err != nil {
		return
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	var totalRead, totalWrite float64
	for name, c := range ioCounters {
		if prev, ok := h.prevDiskRead[name]; ok {
			readDelta := float64(c.ReadBytes-prev) / 10.0
			writeDelta := float64(c.WriteBytes-h.prevDiskWrite[name]) / 10.0
			totalRead += readDelta
			totalWrite += writeDelta
		}
		h.prevDiskRead[name] = c.ReadBytes
		h.prevDiskWrite[name] = c.WriteBytes
	}

	h.readTotalBytesPerSec = totalRead
	h.writeTotalBytesPerSec = totalWrite

	rtPack := basket.GetDefaultPack(pack.TimeTypeRealTime)
	rtPack.Data.PutFloat("DiskReadBytes", float32(totalRead))
	rtPack.Data.PutFloat("DiskWriteBytes", float32(totalWrite))
}

func (h *HostNetDiskPerf) GetRxTotalBytesPerSec() float64 {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.rxTotalBytesPerSec
}

func (h *HostNetDiskPerf) GetTxTotalBytesPerSec() float64 {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.txTotalBytesPerSec
}

func (h *HostNetDiskPerf) GetReadTotalBytesPerSec() float64 {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.readTotalBytesPerSec
}

func (h *HostNetDiskPerf) GetWriteTotalBytesPerSec() float64 {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.writeTotalBytesPerSec
}
