package metrics

// snapshot of server system reading at a particular time
type SystemSnapshot struct {
	CPU    CPUMetrics
	Disk   []DiskMetrics
	Uptime UptimeMetrics
	Memory MemoryMetrics
}

// Load averages in Unix represent how many processes
// are waiting to run, a load of 1.0 on a single-core machine means 100% busy.
type CPUMetrics struct {
	LoadAvg1  float64
	LoadAvg5  float64
	LoadAvg15 float64
	CoreCount int // we will used this to judge if high or not
}

// RAM metrics
type MemoryMetrics struct {
	TotalMB     int
	UsedMB      int
	FreeMB      int
	UsedPercent float64
}

// Disk metrics for a mounted filesystem, like / with respective mount point
type DiskMetrics struct {
	Filesystem  string
	MountPoint  string
	TotalGB     float64
	UsedGB      float64
	AvailableGB float64
	UsedPercent float64
}

// Info on how the server has been running
type UptimeMetrics struct {
	RawOutput string
	Days      int
	Hours     int
}
