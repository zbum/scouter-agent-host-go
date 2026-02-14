package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/zbum/scouter-agent-host-go/internal/config"
	"github.com/zbum/scouter-agent-host-go/internal/counter"
	"github.com/zbum/scouter-agent-host-go/internal/counter/task"
	"github.com/zbum/scouter-agent-host-go/internal/logger"
	"github.com/zbum/scouter-agent-host-go/internal/netio/request"
	"github.com/zbum/scouter-agent-host-go/internal/netio/request/handler"
	"github.com/zbum/scouter-agent-host-go/internal/netio/tcp"
	"github.com/zbum/scouter-agent-host-go/internal/protocol"
)

var (
	Version   = "dev"
	BuildTime = "unknown"
)

func main() {
	fmt.Println("  ____                  _              _   _           _      _                    _   ")
	fmt.Println(" / ___|  ___ ___  _   _| |_ ___ _ __  | | | | ___  ___| |_   / \\   __ _  ___ _ __ | |_ ")
	fmt.Println(" \\___ \\ / __/ _ \\| | | | __/ _ \\ '__| | |_| |/ _ \\/ __| __| / _ \\ / _` |/ _ \\ '_ \\| __|")
	fmt.Println("  ___) | (_| (_) | |_| | ||  __/ |    |  _  | (_) \\__ \\ |_ / ___ \\ (_| |  __/ | | | |_ ")
	fmt.Println(" |____/ \\___\\___/ \\__,_|\\__\\___|_|    |_| |_|\\___/|___/\\__/_/   \\_\\__, |\\___|_| |_|\\__|")
	fmt.Println("                                                                  |___/                ")
	fmt.Printf(" Version: %s (Go) Build: %s\n\n", Version, BuildTime)

	// Initialize configuration
	conf := config.GetInstance()
	logger.Info("Scouter Host Agent Version " + config.AgentVersion + " (Go)")
	conf.PrintConfig()

	// Initialize logger settings
	lg := logger.GetInstance()
	lg.SetLogDir(conf.LogDir)
	lg.SetKeepDays(conf.LogKeepDays)
	lg.SetRotation(conf.LogRotationEnabled)

	// Register request handlers
	registerHandlers()

	// Start TCP manager
	tcp.GetManager()

	// Register and start counter tasks
	registerCounterTasks()
	counter.GetManager().Start()

	logger.Info("Scouter Host Agent started successfully")

	// Create PID file
	pidFile := fmt.Sprintf("%d.scouter", os.Getpid())
	if f, err := os.Create(pidFile); err == nil {
		f.Close()
	}

	// Wait for shutdown signal
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	// Monitor PID file or OS signal
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case sig := <-sigCh:
			logger.Info(fmt.Sprintf("Received signal: %v, shutting down...", sig))
			shutdown(pidFile)
			return
		case <-ticker.C:
			if _, err := os.Stat(pidFile); os.IsNotExist(err) {
				logger.Info("PID file removed, shutting down...")
				shutdown(pidFile)
				return
			}
		}
	}
}

func registerHandlers() {
	proxy := request.GetProxy()
	proxy.Register(protocol.GET_CONFIGURE_WAS, handler.HandleGetConfigure)
	proxy.Register(protocol.SET_CONFIGURE_WAS, handler.HandleSetConfigure)
	proxy.Register(protocol.LIST_CONFIGURE_WAS, handler.HandleListConfigure)
	proxy.Register(protocol.CONFIGURE_DESC, handler.HandleConfigureDesc)
	proxy.Register(protocol.CONFIGURE_VALUE_TYPE, handler.HandleConfigureValueType)
	proxy.Register(protocol.OBJECT_ENV, handler.HandleObjectEnv)
	proxy.Register(protocol.OBJECT_SET_KUBE_SEQ, handler.HandleSetKubeSeq)
	proxy.Register(protocol.HOST_TOP, handler.HandleHostTop)
	proxy.Register(protocol.HOST_DISK_USAGE, handler.HandleHostDiskUsage)
}

func registerCounterTasks() {
	mgr := counter.GetManager()

	hostPerf := task.NewHostPerf()
	mgr.Register(&counter.CounterTask{
		Name:     "HostPerf",
		Interval: 2 * time.Second,
		Fn:       hostPerf.Process,
	})

	netDiskPerf := task.NewHostNetDiskPerf()
	mgr.Register(&counter.CounterTask{
		Name:     "HostNetDiskPerf",
		Interval: 10 * time.Second,
		Fn:       netDiskPerf.Process,
	})

	heartbeat := task.NewAgentHeartBeat()
	mgr.Register(&counter.CounterTask{
		Name:     "AgentHeartBeat",
		Interval: 2 * time.Second,
		Fn:       heartbeat.Process,
	})

	procPerf := task.NewProcPerf()
	mgr.Register(&counter.CounterTask{
		Name:     "ProcPerf",
		Interval: 2 * time.Second,
		Fn:       procPerf.Process,
	})
}

func shutdown(pidFile string) {
	os.Remove(pidFile)
	counter.GetManager().Stop()
	tcp.GetManager().Stop()
	config.GetInstance().Stop()
	logger.GetInstance().Stop()
	fmt.Println("Scouter Host Agent stopped.")
}
