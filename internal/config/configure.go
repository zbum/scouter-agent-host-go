package config

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

var (
	instance *Configure
	once     sync.Once
)

const AgentVersion = "2.21.2"

type Configure struct {
	mu sync.RWMutex

	// Network
	NetLocalUdpIP                  string
	NetLocalUdpPort                int
	NetCollectorIP                 string
	NetCollectorUdpPort            int
	NetCollectorTcpPort            int
	NetCollectorTcpSessionCount    int
	NetCollectorTcpSoTimeoutMs     int
	NetCollectorTcpConnectionTimeoutMs int
	NetUdpPacketMaxBytes           int

	// Object
	MonitoringGroupType string
	ObjType             string
	ObjName             string
	objHash             int32
	TestHostName        string

	// Kubernetes
	Kube                        bool
	KubePodSequenceNameEnabled  bool
	KubePodSequenceNameMinLength int
	KubeSeq                     int

	// Counter
	CounterEnabled             bool
	CounterObjectRegistryPath  string
	CounterNetstatEnabled      bool

	// Logging
	LogUdpObject       bool
	LogRotationEnabled bool
	LogDir             string
	LogKeepDays        int

	// Alert - CPU
	CpuAlertEnabled    bool
	CpuCheckPeriodMs   int64
	CpuAlertIntervalMs int64
	CpuWarningPct      int
	CpuFatalPct        int
	CpuWarningHistory  int
	CpuFatalHistory    int
	CpuValueAvgSec     int

	// Alert - Memory
	MemAlertEnabled    bool
	MemAlertIntervalMs int64
	MemWarningPct      int
	MemFatalPct        int

	// Alert - Disk
	DiskAlertEnabled bool
	DiskWarningPct   int
	DiskFatalPct     int
	DiskIgnoreSizeGb int64
	DiskIgnoreNames  []string

	// Internal
	confPath    string
	lastModTime time.Time
	stopCh      chan struct{}
}

func GetInstance() *Configure {
	once.Do(func() {
		instance = &Configure{
			stopCh: make(chan struct{}),
		}
		instance.setDefaults()
		instance.loadConfig()
		instance.apply()
		go instance.watchConfig()
	})
	return instance
}

func (c *Configure) setDefaults() {
	c.NetCollectorIP = "127.0.0.1"
	c.NetCollectorUdpPort = 6100
	c.NetCollectorTcpPort = 6100
	c.NetCollectorTcpSessionCount = 1
	c.NetCollectorTcpSoTimeoutMs = 60000
	c.NetCollectorTcpConnectionTimeoutMs = 3000
	c.NetUdpPacketMaxBytes = 60000

	c.CounterEnabled = true
	c.CounterObjectRegistryPath = "/tmp/scouter"
	c.CounterNetstatEnabled = true

	c.LogRotationEnabled = true
	c.LogDir = "./logs"
	c.LogKeepDays = 365

	c.CpuAlertEnabled = true
	c.CpuCheckPeriodMs = 300000
	c.CpuAlertIntervalMs = 30000
	c.CpuWarningPct = 70
	c.CpuFatalPct = 90
	c.CpuWarningHistory = 3
	c.CpuFatalHistory = 3
	c.CpuValueAvgSec = 10

	c.MemAlertEnabled = false
	c.MemAlertIntervalMs = 30000
	c.MemWarningPct = 80
	c.MemFatalPct = 90

	c.DiskAlertEnabled = true
	c.DiskWarningPct = 70
	c.DiskFatalPct = 90
	c.DiskIgnoreSizeGb = 9000

	c.KubePodSequenceNameEnabled = true
	c.KubePodSequenceNameMinLength = 18
}

func (c *Configure) loadConfig() {
	c.confPath = c.getPropertyFilePath()
	props := c.readProperties(c.confPath)
	c.applyProperties(props)
}

func (c *Configure) getPropertyFilePath() string {
	confDir := "./conf"
	return filepath.Join(confDir, "scouter.conf")
}

func (c *Configure) readProperties(path string) map[string]string {
	props := make(map[string]string)
	file, err := os.Open(path)
	if err != nil {
		return props
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		idx := strings.Index(line, "=")
		if idx < 0 {
			continue
		}
		key := strings.TrimSpace(line[:idx])
		val := strings.TrimSpace(line[idx+1:])
		props[key] = val
	}
	return props
}

func (c *Configure) applyProperties(props map[string]string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.NetLocalUdpIP = getString(props, "net_local_udp_ip", c.NetLocalUdpIP)
	c.NetLocalUdpPort = getInt(props, "net_local_udp_port", c.NetLocalUdpPort)
	c.NetCollectorIP = getString(props, "net_collector_ip", c.NetCollectorIP)
	c.NetCollectorUdpPort = getInt(props, "net_collector_udp_port", c.NetCollectorUdpPort)
	c.NetCollectorTcpPort = getInt(props, "net_collector_tcp_port", c.NetCollectorTcpPort)
	c.NetCollectorTcpSessionCount = getInt(props, "net_collector_tcp_session_count", c.NetCollectorTcpSessionCount)
	c.NetCollectorTcpSoTimeoutMs = getInt(props, "net_collector_tcp_so_timeout_ms", c.NetCollectorTcpSoTimeoutMs)
	c.NetCollectorTcpConnectionTimeoutMs = getInt(props, "net_collector_tcp_connection_timeout_ms", c.NetCollectorTcpConnectionTimeoutMs)
	c.NetUdpPacketMaxBytes = getInt(props, "net_udp_packet_max_bytes", c.NetUdpPacketMaxBytes)

	c.MonitoringGroupType = getString(props, "monitoring_group_type", c.MonitoringGroupType)
	c.ObjType = getString(props, "obj_type", c.ObjType)
	c.ObjName = getString(props, "obj_name", c.ObjName)
	c.TestHostName = getString(props, "test_host_name", c.TestHostName)

	c.Kube = getBool(props, "kube", c.Kube)
	c.KubePodSequenceNameEnabled = getBool(props, "kube_pod_sequence_name_enabled", c.KubePodSequenceNameEnabled)
	c.KubePodSequenceNameMinLength = getInt(props, "kube_pod_sequence_name_min_length", c.KubePodSequenceNameMinLength)

	c.CounterEnabled = getBool(props, "counter_enabled", c.CounterEnabled)
	c.CounterObjectRegistryPath = getString(props, "counter_object_registry_path", c.CounterObjectRegistryPath)
	c.CounterNetstatEnabled = getBool(props, "counter_netstat_enabled", c.CounterNetstatEnabled)

	c.LogUdpObject = getBool(props, "log_udp_object", c.LogUdpObject)
	c.LogRotationEnabled = getBool(props, "log_rotation_enabled", c.LogRotationEnabled)
	c.LogDir = getString(props, "log_dir", c.LogDir)
	c.LogKeepDays = getInt(props, "log_keep_days", c.LogKeepDays)

	c.CpuAlertEnabled = getBool(props, "cpu_alert_enabled", c.CpuAlertEnabled)
	c.CpuCheckPeriodMs = getInt64(props, "cpu_check_period_ms", c.CpuCheckPeriodMs)
	c.CpuAlertIntervalMs = getInt64(props, "cpu_alert_interval_ms", c.CpuAlertIntervalMs)
	c.CpuWarningPct = getInt(props, "cpu_warning_pct", c.CpuWarningPct)
	c.CpuFatalPct = getInt(props, "cpu_fatal_pct", c.CpuFatalPct)
	c.CpuWarningHistory = getInt(props, "cpu_warning_history", c.CpuWarningHistory)
	c.CpuFatalHistory = getInt(props, "cpu_fatal_history", c.CpuFatalHistory)
	c.CpuValueAvgSec = getInt(props, "_cpu_value_avg_sec", c.CpuValueAvgSec)

	c.MemAlertEnabled = getBool(props, "mem_alert_enabled", c.MemAlertEnabled)
	c.MemAlertIntervalMs = getInt64(props, "mem_alert_interval_ms", c.MemAlertIntervalMs)
	c.MemWarningPct = getInt(props, "mem_warning_pct", c.MemWarningPct)
	c.MemFatalPct = getInt(props, "mem_fatal_pct", c.MemFatalPct)

	c.DiskAlertEnabled = getBool(props, "disk_alert_enabled", c.DiskAlertEnabled)
	c.DiskWarningPct = getInt(props, "disk_warning_pct", c.DiskWarningPct)
	c.DiskFatalPct = getInt(props, "disk_fatal_pct", c.DiskFatalPct)
	c.DiskIgnoreSizeGb = getInt64(props, "disk_ignore_size_gb", c.DiskIgnoreSizeGb)
	ignoreNames := getString(props, "disk_ignore_names", "")
	if ignoreNames != "" {
		c.DiskIgnoreNames = strings.Split(ignoreNames, ",")
		for i := range c.DiskIgnoreNames {
			c.DiskIgnoreNames[i] = strings.TrimSpace(c.DiskIgnoreNames[i])
		}
	}
}

func (c *Configure) apply() {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.ObjType == "" {
		c.ObjType = detectOSType()
	}
	if c.MonitoringGroupType != "" {
		c.ObjType = c.MonitoringGroupType
	}

	if os.Getenv("KUBERNETES_SERVICE_HOST") != "" {
		c.Kube = true
	}

	if c.ObjName == "" {
		c.ObjName = "/" + c.getHostName()
	} else if !strings.HasPrefix(c.ObjName, "/") {
		c.ObjName = "/" + c.ObjName
	}

	c.objHash = hashString(c.ObjName)
}

func (c *Configure) watchConfig() {
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-c.stopCh:
			return
		case <-ticker.C:
			info, err := os.Stat(c.confPath)
			if err != nil {
				continue
			}
			if info.ModTime().After(c.lastModTime) {
				c.lastModTime = info.ModTime()
				props := c.readProperties(c.confPath)
				c.applyProperties(props)
				c.apply()
				log.Println("[Config] Configuration reloaded")
			}
		}
	}
}

func (c *Configure) GetObjName() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.ObjName
}

func (c *Configure) GetObjHash() int32 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.objHash
}

func (c *Configure) GetObjType() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.ObjType
}

func (c *Configure) getHostName() string {
	if c.TestHostName != "" {
		return c.TestHostName
	}
	hostname, err := os.Hostname()
	if err != nil {
		return "unknown"
	}
	return hostname
}

func (c *Configure) GetHostName() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.getHostName()
}

func (c *Configure) Stop() {
	close(c.stopCh)
}

func (c *Configure) GetConfigText() string {
	data, err := os.ReadFile(c.confPath)
	if err != nil {
		return ""
	}
	return string(data)
}

func (c *Configure) SaveConfigText(text string) error {
	dir := filepath.Dir(c.confPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	if err := os.WriteFile(c.confPath, []byte(text), 0644); err != nil {
		return err
	}
	props := c.readProperties(c.confPath)
	c.applyProperties(props)
	c.apply()
	return nil
}

func (c *Configure) PrintConfig() {
	c.mu.RLock()
	defer c.mu.RUnlock()
	fmt.Printf("  obj_type      = %s\n", c.ObjType)
	fmt.Printf("  obj_name      = %s\n", c.ObjName)
	fmt.Printf("  obj_hash      = %d\n", c.objHash)
	fmt.Printf("  collector_ip  = %s\n", c.NetCollectorIP)
	fmt.Printf("  collector_udp = %d\n", c.NetCollectorUdpPort)
	fmt.Printf("  collector_tcp = %d\n", c.NetCollectorTcpPort)
}

func (c *Configure) GetKeyValueInfo() map[string]string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return map[string]string{
		"net_collector_ip":                     c.NetCollectorIP,
		"net_collector_udp_port":               strconv.Itoa(c.NetCollectorUdpPort),
		"net_collector_tcp_port":               strconv.Itoa(c.NetCollectorTcpPort),
		"net_collector_tcp_session_count":       strconv.Itoa(c.NetCollectorTcpSessionCount),
		"net_collector_tcp_so_timeout_ms":       strconv.Itoa(c.NetCollectorTcpSoTimeoutMs),
		"net_collector_tcp_connection_timeout_ms": strconv.Itoa(c.NetCollectorTcpConnectionTimeoutMs),
		"net_udp_packet_max_bytes":             strconv.Itoa(c.NetUdpPacketMaxBytes),
		"obj_type":                             c.ObjType,
		"obj_name":                             c.ObjName,
		"monitoring_group_type":                c.MonitoringGroupType,
		"counter_enabled":                      strconv.FormatBool(c.CounterEnabled),
		"counter_object_registry_path":         c.CounterObjectRegistryPath,
		"counter_netstat_enabled":              strconv.FormatBool(c.CounterNetstatEnabled),
		"log_dir":                              c.LogDir,
		"log_rotation_enabled":                 strconv.FormatBool(c.LogRotationEnabled),
		"log_keep_days":                        strconv.Itoa(c.LogKeepDays),
		"cpu_alert_enabled":                    strconv.FormatBool(c.CpuAlertEnabled),
		"cpu_warning_pct":                      strconv.Itoa(c.CpuWarningPct),
		"cpu_fatal_pct":                        strconv.Itoa(c.CpuFatalPct),
		"mem_alert_enabled":                    strconv.FormatBool(c.MemAlertEnabled),
		"mem_warning_pct":                      strconv.Itoa(c.MemWarningPct),
		"mem_fatal_pct":                        strconv.Itoa(c.MemFatalPct),
		"disk_alert_enabled":                   strconv.FormatBool(c.DiskAlertEnabled),
		"disk_warning_pct":                     strconv.Itoa(c.DiskWarningPct),
		"disk_fatal_pct":                       strconv.Itoa(c.DiskFatalPct),
	}
}

func detectOSType() string {
	switch runtime.GOOS {
	case "linux":
		return "linux"
	case "darwin":
		return "osx"
	case "windows":
		return "windows"
	case "aix":
		return "aix"
	default:
		return runtime.GOOS
	}
}

// CRC32 table matching Java's scouter.util.HashUtil
var crc32Table = [256]uint32{
	0x00000000, 0x77073096, 0xee0e612c, 0x990951ba, 0x076dc419, 0x706af48f, 0xe963a535, 0x9e6495a3,
	0x0edb8832, 0x79dcb8a4, 0xe0d5e91e, 0x97d2d988, 0x09b64c2b, 0x7eb17cbd, 0xe7b82d07, 0x90bf1d91,
	0x1db71064, 0x6ab020f2, 0xf3b97148, 0x84be41de, 0x1adad47d, 0x6ddde4eb, 0xf4d4b551, 0x83d385c7,
	0x136c9856, 0x646ba8c0, 0xfd62f97a, 0x8a65c9ec, 0x14015c4f, 0x63066cd9, 0xfa0f3d63, 0x8d080df5,
	0x3b6e20c8, 0x4c69105e, 0xd56041e4, 0xa2677172, 0x3c03e4d1, 0x4b04d447, 0xd20d85fd, 0xa50ab56b,
	0x35b5a8fa, 0x42b2986c, 0xdbbbc9d6, 0xacbcf940, 0x32d86ce3, 0x45df5c75, 0xdcd60dcf, 0xabd13d59,
	0x26d930ac, 0x51de003a, 0xc8d75180, 0xbfd06116, 0x21b4f4b5, 0x56b3c423, 0xcfba9599, 0xb8bda50f,
	0x2802b89e, 0x5f058808, 0xc60cd9b2, 0xb10be924, 0x2f6f7c87, 0x58684c11, 0xc1611dab, 0xb6662d3d,
	0x76dc4190, 0x01db7106, 0x98d220bc, 0xefd5102a, 0x71b18589, 0x06b6b51f, 0x9fbfe4a5, 0xe8b8d433,
	0x7807c9a2, 0x0f00f934, 0x9609a88e, 0xe10e9818, 0x7f6a0dbb, 0x086d3d2d, 0x91646c97, 0xe6635c01,
	0x6b6b51f4, 0x1c6c6162, 0x856530d8, 0xf262004e, 0x6c0695ed, 0x1b01a57b, 0x8208f4c1, 0xf50fc457,
	0x65b0d9c6, 0x12b7e950, 0x8bbeb8ea, 0xfcb9887c, 0x62dd1ddf, 0x15da2d49, 0x8cd37cf3, 0xfbd44c65,
	0x4db26158, 0x3ab551ce, 0xa3bc0074, 0xd4bb30e2, 0x4adfa541, 0x3dd895d7, 0xa4d1c46d, 0xd3d6f4fb,
	0x4369e96a, 0x346ed9fc, 0xad678846, 0xda60b8d0, 0x44042d73, 0x33031de5, 0xaa0a4c5f, 0xdd0d7cc9,
	0x5005713c, 0x270241aa, 0xbe0b1010, 0xc90c2086, 0x5768b525, 0x206f85b3, 0xb966d409, 0xce61e49f,
	0x5edef90e, 0x29d9c998, 0xb0d09822, 0xc7d7a8b4, 0x59b33d17, 0x2eb40d81, 0xb7bd5c3b, 0xc0ba6cad,
	0xedb88320, 0x9abfb3b6, 0x03b6e20c, 0x74b1d29a, 0xead54739, 0x9dd277af, 0x04db2615, 0x73dc1683,
	0xe3630b12, 0x94643b84, 0x0d6d6a3e, 0x7a6a5aa8, 0xe40ecf0b, 0x9309ff9d, 0x0a00ae27, 0x7d079eb1,
	0xf00f9344, 0x8708a3d2, 0x1e01f268, 0x6906c2fe, 0xf762575d, 0x806567cb, 0x196c3671, 0x6e6b06e7,
	0xfed41b76, 0x89d32be0, 0x10da7a5a, 0x67dd4acc, 0xf9b9df6f, 0x8ebeeff9, 0x17b7be43, 0x60b08ed5,
	0xd6d6a3e8, 0xa1d1937e, 0x38d8c2c4, 0x4fdff252, 0xd1bb67f1, 0xa6bc5767, 0x3fb506dd, 0x48b2364b,
	0xd80d2bda, 0xaf0a1b4c, 0x36034af6, 0x41047a60, 0xdf60efc3, 0xa867df55, 0x316e8eef, 0x4669be79,
	0xcb61b38c, 0xbc66831a, 0x256fd2a0, 0x5268e236, 0xcc0c7795, 0xbb0b4703, 0x220216b9, 0x5505262f,
	0xc5ba3bbe, 0xb2bd0b28, 0x2bb45a92, 0x5cb36a04, 0xc2d7ffa7, 0xb5d0cf31, 0x2cd99e8b, 0x5bdeae1d,
	0x9b64c2b0, 0xec63f226, 0x756aa39c, 0x026d930a, 0x9c0906a9, 0xeb0e363f, 0x72076785, 0x05005713,
	0x95bf4a82, 0xe2b87a14, 0x7bb12bae, 0x0cb61b38, 0x92d28e9b, 0xe5d5be0d, 0x7cdcefb7, 0x0bdbdf21,
	0x86d3d2d4, 0xf1d4e242, 0x68ddb3f8, 0x1fda836e, 0x81be16cd, 0xf6b9265b, 0x6fb077e1, 0x18b74777,
	0x88085ae6, 0xff0f6a70, 0x66063bca, 0x11010b5c, 0x8f659eff, 0xf862ae69, 0x616bffd3, 0x166ccf45,
	0xa00ae278, 0xd70dd2ee, 0x4e048354, 0x3903b3c2, 0xa7672661, 0xd06016f7, 0x4969474d, 0x3e6e77db,
	0xaed16a4a, 0xd9d65adc, 0x40df0b66, 0x37d83bf0, 0xa9bcae53, 0xdebb9ec5, 0x47b2cf7f, 0x30b5ffe9,
	0xbdbdf21c, 0xcabac28a, 0x53b39330, 0x24b4a3a6, 0xbad03605, 0xcdd70693, 0x54de5729, 0x23d967bf,
	0xb3667a2e, 0xc4614ab8, 0x5d681b02, 0x2a6f2b94, 0xb40bbe37, 0xc30c8ea1, 0x5a05df1b, 0x2d02ef8d,
}

func hashString(s string) int32 {
	crc := uint32(0xffffffff)
	for _, b := range []byte(s) {
		crc = (crc >> 8) ^ crc32Table[(crc^uint32(b))&0xff]
	}
	return int32(crc ^ 0xffffffff)
}

func getString(props map[string]string, key, defaultVal string) string {
	if v, ok := props[key]; ok && v != "" {
		return v
	}
	return defaultVal
}

func getInt(props map[string]string, key string, defaultVal int) int {
	if v, ok := props[key]; ok {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return defaultVal
}

func getInt64(props map[string]string, key string, defaultVal int64) int64 {
	if v, ok := props[key]; ok {
		if i, err := strconv.ParseInt(v, 10, 64); err == nil {
			return i
		}
	}
	return defaultVal
}

func getBool(props map[string]string, key string, defaultVal bool) bool {
	if v, ok := props[key]; ok {
		if b, err := strconv.ParseBool(v); err == nil {
			return b
		}
	}
	return defaultVal
}
