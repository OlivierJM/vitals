package collector

import (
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

	return metrics.SystemSnapshot{}, nil // we will come to this later to add full captured snapshot
}

func (c *Collector) collectCPU() (metrics.CPUMetrics, error) {
	output, err := c.commander.RunCommand("uptime")

	if err != nil {
		return metrics.CPUMetrics{}, err
	}
	return parseLoadAverage(strings.TrimSpace(output))
}
