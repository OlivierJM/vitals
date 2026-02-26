package collector

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/olivierjm/vitals/internal/metrics"
)

// parse the output of uptime to a meaningful CPUMetrics struct
// value we get looks like this "22:35  up 11 days, 12:29, 13 users, load averages: 2.16 2.23 2.30"
func parseLoadAverage(output string) (metrics.CPUMetrics, error) {
	// idx := strings.Index(output, "load average:")

	// if idx == -1 {
	// 	return metrics.CPUMetrics{}, fmt.Errorf("could not find 'load average' in: %s", output)
	// }
	//
	_, after, found := strings.Cut(output, "load average:")

	if !found {
		return metrics.CPUMetrics{}, fmt.Errorf("could not find 'load average' in: %s", output)
	}

	// after finding the load average in the output of uptime, we get its value in that string
	// we expect to get something like this 2.16 2.23 2.30
	// loadAveragePart := strings.TrimSpace(output[idx+len("load average:"):])
	// loadAveragePart := strings.Trim

	parts := strings.Split(after, ",") // we need to check properly on some OSes like MAC we'd need to split by space

	if len(parts) < 3 { // we check before there are 3 figures in load [2.16] [2.23] [2.30]
		return metrics.CPUMetrics{}, fmt.Errorf("unexpected load average format, %s", after)
	}

	// convert the strings into floats(64 to be exact) for all 3 values we need
	load1, err := strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
	if err != nil {
		return metrics.CPUMetrics{}, fmt.Errorf("failed to parse load1: %w", err)
	}

	load5, err := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
	if err != nil {
		return metrics.CPUMetrics{}, fmt.Errorf("failed to parse load5: %w", err)
	}

	load15, err := strconv.ParseFloat(strings.TrimSpace(parts[2]), 64)
	if err != nil {
		return metrics.CPUMetrics{}, fmt.Errorf("failed to parse load15: %w", err)
	}

	return metrics.CPUMetrics{
		LoadAvg1:  load1,
		LoadAvg5:  load5,
		LoadAvg15: load15,
	}, nil
}

// We expect the output of free -m to look similar to this, we most care about Mem:
// note: this is a linux OS we are targetting for now
//
//	              total        used        free      shared  buff/cache   available
//	Mem:           7976        3241        1200         102        1535        4300
//	Swap:          2047           0        2047
func parseMemory(output string) (metrics.MemoryMetrics, error) {
	lines := strings.SplitSeq(output, "\n")

	for line := range lines {
		if !strings.HasPrefix(line, "Mem:") {
			continue
		}
		// we find the line with Mem: so something like this  Mem:    7976 3241 1200  102 1535 4300
		fields := strings.Fields(line)
		if len(fields) < 3 {
			return metrics.MemoryMetrics{}, fmt.Errorf("unexpected memory format: %s", line)
		}

		// fields[0] = "Mem:", fields[1] = total, fields[2] = used, fields[3] = free
		total, err := strconv.Atoi(fields[1])
		if err != nil {
			return metrics.MemoryMetrics{}, fmt.Errorf("failed to parse total memory: %w", err)
		}

		used, err := strconv.Atoi(fields[2])
		if err != nil {
			return metrics.MemoryMetrics{}, fmt.Errorf("failed to parse used memory: %w", err)
		}

		free, err := strconv.Atoi(fields[2])
		if err != nil {
			return metrics.MemoryMetrics{}, fmt.Errorf("failed to parse free memory: %w", err)
		}

		usedPercent := float64(used) / float64(total) * 100

		return metrics.MemoryMetrics{
			TotalMB:     total,
			UsedMB:      used,
			FreeMB:      free,
			UsedPercent: usedPercent,
		}, nil
	}
	return metrics.MemoryMetrics{}, fmt.Errorf("could not find Mem: line in the given output")
}

// df -h returns an output that looks like this, we parse it to get what we need
//
//	Filesystem      Size  Used Avail Use% Mounted on
//	/dev/sda1        20G   14G  4.8G  75% /
//	tmpfs           3.9G     0  3.9G   0% /dev/shm
func parseDisk(output string) ([]metrics.DiskMetrics, error) {
	lines := strings.SplitSeq(output, "\n")

	var disks []metrics.DiskMetrics

	for line := range lines {
		// here we skip the header
		if strings.HasPrefix(line, "Filesystem") || !strings.HasPrefix((line), "/dev/") {
			continue
		}

		fields := strings.Fields(line)

		// since we expect this line to have 6 items if there's less then we skip that line
		// expected: [/dev/sda1,  20G,  14G,  4.8G,  75%, /]
		if len(fields) < 6 {
			continue
		}
		usedPercentStr := strings.TrimSuffix(fields[0], "%")
		usedPercent, err := strconv.ParseFloat(usedPercentStr, 64)

		if err != nil {
			continue
		}

		disks = append(disks, metrics.DiskMetrics{
			Filesystem:  fields[0],
			TotalGB:     parseSize(fields[1]),
			UsedGB:      parseSize(fields[2]),
			AvailableGB: parseSize(fields[3]),
			UsedPercent: usedPercent,
			MountPoint:  fields[5],
		})
	}
	return disks, nil
}

// this parses sizes in human readable values
func parseSize(s string) float64 {
	if len(s) == 0 {
		return 0
	}

	unit := string(s[len(s)-1]) // like character like G in 14G
	numStr := s[:len(s)-1]

	value, err := strconv.ParseFloat(numStr, 64)

	if err != nil {
		return 0
	}

	switch strings.ToUpper(unit) {
	case "G":
		return value
	case "M":
		return value / 1024
	case "K":
		return value / 1024 / 1024
	case "T":
		return value * 1024
	default:
		return value
	}

}

func parseUptime(output string) metrics.UptimeMetrics {
	uptime := metrics.UptimeMetrics{RawOutput: output}

	if idx := strings.Index(output, "day"); idx != -1 {
		// walk backwards to find the number
		numStr := extractNumberBefore(output, idx)
		uptime.Hours, _ = strconv.Atoi(numStr)
	}
	return uptime
}

func extractNumberBefore(s string, idx int) string {
	sub := strings.TrimSpace(s[:idx])

	lastSpace := strings.LastIndex(sub, " ")
	if lastSpace == -1 {
		return sub
	}
	return sub[lastSpace+1:]
}
