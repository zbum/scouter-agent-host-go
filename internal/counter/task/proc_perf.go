package task

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/shirou/gopsutil/v4/process"

	"github.com/zbum/scouter-agent-host-go/internal/config"
	"github.com/zbum/scouter-agent-host-go/internal/counter"
	"github.com/zbum/scouter-agent-host-go/internal/logger"
	"github.com/zbum/scouter-agent-host-go/internal/protocol/pack"
)

type ProcPerf struct {
	prevCpuTimes map[int32]float64
}

func NewProcPerf() *ProcPerf {
	return &ProcPerf{
		prevCpuTimes: make(map[int32]float64),
	}
}

func (p *ProcPerf) Process(basket *counter.CounterBasket) {
	conf := config.GetInstance()
	registryPath := conf.CounterObjectRegistryPath

	entries, err := os.ReadDir(registryPath)
	if err != nil {
		return
	}

	ctx := context.Background()
	now := time.Now()

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasSuffix(name, ".scouter") {
			continue
		}

		info, err := entry.Info()
		if err != nil {
			continue
		}

		// Remove stale files (older than 5 seconds)
		if now.Sub(info.ModTime()) > 5*time.Second {
			os.Remove(filepath.Join(registryPath, name))
			continue
		}

		pidStr := strings.TrimSuffix(name, ".scouter")
		pid, err := strconv.ParseInt(pidStr, 10, 32)
		if err != nil {
			continue
		}

		// Read object name from file
		data, err := os.ReadFile(filepath.Join(registryPath, name))
		if err != nil {
			continue
		}
		objName := strings.TrimSpace(string(data))
		if objName == "" {
			continue
		}

		// Get process CPU
		proc, err := process.NewProcessWithContext(ctx, int32(pid))
		if err != nil {
			continue
		}

		cpuPct, err := proc.CPUPercentWithContext(ctx)
		if err != nil {
			logger.PrintlnThrottled("PROC", 30, "Failed to get CPU for PID "+pidStr)
			continue
		}

		rtPack := basket.GetPack(objName, pack.TimeTypeRealTime)
		rtPack.Data.PutFloat("ProcCpu", float32(cpuPct))

		fmPack := basket.GetPack(objName, pack.TimeTypeFiveMin)
		fmPack.Data.PutFloat("ProcCpu", float32(cpuPct))
	}
}
