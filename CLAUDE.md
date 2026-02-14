# Scouter Agent Host Go

Go port of the Java Scouter Host Agent (`scouter.agent.host`).

## Project Reference
- Original Java project: `/Users/zbum/IdeaProjects/scouter/scouter.agent.host`
- Go server project: `/Users/zbum/IdeaProjects/zbum/scouter-server-go`

## Build & Test
- `make build` - Build binary to `dist/`
- `make test` - Run tests with coverage
- `make run` - Build and run
- `make fmt` - Format code
- `make tidy` - Tidy go.mod

## Architecture
- Protocol layer copied from `scouter-server-go` (binary wire format must match exactly)
- System metrics collected via `gopsutil/v4` (equivalent to Java OSHI)
- Counter tasks run as goroutines with configurable intervals
- UDP for sending metrics/heartbeat/alerts to collector
- TCP for receiving commands from collector (server→agent RPC)

## Key Mappings (Java → Go)
- `Configure.java` → `internal/config/configure.go`
- `counter/task/HostPerf.java` → `internal/counter/task/host_perf.go`
- `counter/task/AgentHeartBeat.java` → `internal/counter/task/heartbeat.go`
- `netio/data/net/DataUdpAgent.java` → `internal/netio/data/udp_agent.go`
- `netio/data/net/TcpWorker.java` → `internal/netio/tcp/tcp_worker.go`
