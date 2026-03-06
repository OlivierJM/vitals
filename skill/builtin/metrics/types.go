package metrics

// SystemSnapshot is a snapshot of server system metrics at a point in time.
type SystemSnapshot struct {
	CPU    CPUMetrics
	Disk   []DiskMetrics
	Uptime UptimeMetrics
	Memory MemoryMetrics
}

// CPUMetrics holds CPU load information.
// Load averages in Unix represent how many processes are waiting to run.
// A load of 1.0 on a single-core machine means 100% busy.
type CPUMetrics struct {
	LoadAvg1  float64
	LoadAvg5  float64
	LoadAvg15 float64
	CoreCount int
}

// MemoryMetrics holds RAM usage information.
type MemoryMetrics struct {
	TotalMB     int
	UsedMB      int
	FreeMB      int
	UsedPercent float64
}

// DiskMetrics holds per-filesystem disk usage.
type DiskMetrics struct {
	Filesystem  string
	MountPoint  string
	TotalGB     float64
	UsedGB      float64
	AvailableGB float64
	UsedPercent float64
}

// UptimeMetrics holds system uptime information.
type UptimeMetrics struct {
	RawOutput string
	Days      int
	Hours     int
}

// NetworkMetrics holds network interface throughput.
type NetworkMetrics struct {
	Interface string
	RxBytes   uint64
	TxBytes   uint64
}

// IOMetrics holds disk I/O statistics.
type IOMetrics struct {
	Device     string
	ReadKBps   float64
	WriteKBps  float64
	UtilPct    float64
}
