package collector

import (
	"fmt"
	"strings"

	"github.com/olivierjm/vitals/internal/metrics"
)

type Commander interface {
	RunCommand(command string) (string, error)
}

type Collector struct {
	commander Commander
}

func NewCollector(commander Commander) *Collector {
	return &Collector{commander: commander}
}

// Collect all metrics and return a snapshot struct we created earlier.
func (c *Collector) Collect() (metrics.SystemSnapshot, error) {
	// We declare an empty snapshot upfront.
	// If any step fails, we return this empty snapshot + the error.
	var snapshot metrics.SystemSnapshot

	cpu, err := c.collectCPU()
	if err != nil {
		return snapshot, fmt.Errorf("CPU collection failed: %w", err)
	}
	snapshot.CPU = cpu

	mem, err := c.collectMemory()
	if err != nil {
		return snapshot, fmt.Errorf("memory collection failed: %w", err)
	}
	snapshot.Memory = mem

	disks, err := c.collectDisk()
	if err != nil {
		return snapshot, fmt.Errorf("disk collection failed: %w", err)
	}
	snapshot.Disk = disks

	uptime, err := c.collectUptime()
	if err != nil {
		return snapshot, fmt.Errorf("uptime collection failed: %w", err)
	}
	snapshot.Uptime = uptime

	return snapshot, nil
}

func (c *Collector) collectCPU() (metrics.CPUMetrics, error) {
	output, err := c.commander.RunCommand("uptime")

	if err != nil {
		return metrics.CPUMetrics{}, err
	}
	return parseLoadAverage(strings.TrimSpace(output))
}

func (c *Collector) collectUptime() (metrics.UptimeMetrics, error) {
	output, err := c.commander.RunCommand("uptime -p")
	if err != nil {
		return metrics.UptimeMetrics{}, err
	}

	return parseUptime(strings.TrimSpace(output)), nil
}

func (c *Collector) collectDisk() ([]metrics.DiskMetrics, error) {
	output, err := c.commander.RunCommand("df -h")
	if err != nil {
		return nil, err
	}

	return parseDisk(strings.TrimSpace(output))
}

func (c *Collector) collectMemory() (metrics.MemoryMetrics, error) {
	output, err := c.commander.RunCommand("free -m")

	if err != nil {
		return metrics.MemoryMetrics{}, err
	}
	return parseMemory(strings.TrimSpace(output))
}
