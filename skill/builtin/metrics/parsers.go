package metrics

import (
	"fmt"
	"strconv"
	"strings"
)

// parseLoadAverage parses the output of `uptime` to extract load averages.
// Example: "22:35  up 11 days, 12:29, 13 users, load average: 2.16, 2.23, 2.30"
func parseLoadAverage(output string) (CPUMetrics, error) {
	_, after, found := strings.Cut(output, "load average:")

	if !found {
		return CPUMetrics{}, fmt.Errorf("could not find 'load average' in: %s", output)
	}

	parts := strings.Split(after, ",")

	if len(parts) < 3 {
		return CPUMetrics{}, fmt.Errorf("unexpected load average format: %s", after)
	}

	load1, err := strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
	if err != nil {
		return CPUMetrics{}, fmt.Errorf("failed to parse load1: %w", err)
	}

	load5, err := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
	if err != nil {
		return CPUMetrics{}, fmt.Errorf("failed to parse load5: %w", err)
	}

	load15, err := strconv.ParseFloat(strings.TrimSpace(parts[2]), 64)
	if err != nil {
		return CPUMetrics{}, fmt.Errorf("failed to parse load15: %w", err)
	}

	return CPUMetrics{
		LoadAvg1:  load1,
		LoadAvg5:  load5,
		LoadAvg15: load15,
	}, nil
}

// parseCoreCount parses the output of `nproc`.
func parseCoreCount(output string) (int, error) {
	n, err := strconv.Atoi(strings.TrimSpace(output))
	if err != nil {
		return 0, fmt.Errorf("failed to parse core count: %w", err)
	}
	return n, nil
}

// parseMemory parses the output of `free -m`.
//
//	              total        used        free      shared  buff/cache   available
//	Mem:           7976        3241        1200         102        1535        4300
//	Swap:          2047           0        2047
func parseMemory(output string) (MemoryMetrics, error) {
	for line := range strings.SplitSeq(output, "\n") {
		if !strings.HasPrefix(line, "Mem:") {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 4 {
			return MemoryMetrics{}, fmt.Errorf("unexpected memory format: %s", line)
		}

		// fields[0] = "Mem:", fields[1] = total, fields[2] = used, fields[3] = free
		total, err := strconv.Atoi(fields[1])
		if err != nil {
			return MemoryMetrics{}, fmt.Errorf("failed to parse total memory: %w", err)
		}

		used, err := strconv.Atoi(fields[2])
		if err != nil {
			return MemoryMetrics{}, fmt.Errorf("failed to parse used memory: %w", err)
		}

		free, err := strconv.Atoi(fields[3])
		if err != nil {
			return MemoryMetrics{}, fmt.Errorf("failed to parse free memory: %w", err)
		}

		usedPercent := float64(used) / float64(total) * 100

		return MemoryMetrics{
			TotalMB:     total,
			UsedMB:      used,
			FreeMB:      free,
			UsedPercent: usedPercent,
		}, nil
	}
	return MemoryMetrics{}, fmt.Errorf("could not find Mem: line in the given output")
}

// parseDisk parses the output of `df -h`.
//
//	Filesystem      Size  Used Avail Use% Mounted on
//	/dev/sda1        20G   14G  4.8G  75% /
//	tmpfs           3.9G     0  3.9G   0% /dev/shm
func parseDisk(output string) ([]DiskMetrics, error) {
	var disks []DiskMetrics

	for line := range strings.SplitSeq(output, "\n") {
		if strings.HasPrefix(line, "Filesystem") || !strings.HasPrefix(line, "/dev/") {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 6 {
			continue
		}

		// fields[4] is the "Use%" column like "75%"
		usedPercentStr := strings.TrimSuffix(fields[4], "%")
		usedPercent, err := strconv.ParseFloat(usedPercentStr, 64)
		if err != nil {
			continue
		}

		disks = append(disks, DiskMetrics{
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

// parseSize converts human-readable sizes (14G, 3.9M, etc.) to GB.
func parseSize(s string) float64 {
	if len(s) == 0 {
		return 0
	}

	unit := string(s[len(s)-1])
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

// parseUptime parses the output of `uptime -p`.
// Example: "up 11 days, 12 hours, 30 minutes"
func parseUptime(output string) UptimeMetrics {
	uptime := UptimeMetrics{RawOutput: output}

	if idx := strings.Index(output, "day"); idx != -1 {
		numStr := extractNumberBefore(output, idx)
		uptime.Days, _ = strconv.Atoi(numStr)
	}

	if idx := strings.Index(output, "hour"); idx != -1 {
		numStr := extractNumberBefore(output, idx)
		uptime.Hours, _ = strconv.Atoi(numStr)
	}

	return uptime
}

// parseNetworkDev parses /proc/net/dev output.
func parseNetworkDev(output string) []NetworkMetrics {
	var nets []NetworkMetrics
	for line := range strings.SplitSeq(output, "\n") {
		line = strings.TrimSpace(line)
		if !strings.Contains(line, ":") || strings.HasPrefix(line, "Inter") || strings.HasPrefix(line, "face") {
			continue
		}
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}
		iface := strings.TrimSpace(parts[0])
		if iface == "lo" {
			continue
		}
		fields := strings.Fields(parts[1])
		if len(fields) < 9 {
			continue
		}
		rxBytes, _ := strconv.ParseUint(fields[0], 10, 64)
		txBytes, _ := strconv.ParseUint(fields[8], 10, 64)
		nets = append(nets, NetworkMetrics{
			Interface: iface,
			RxBytes:   rxBytes,
			TxBytes:   txBytes,
		})
	}
	return nets
}

// parseIOStat parses `iostat -x 1 2` output (uses the second sample).
func parseIOStat(output string) []IOMetrics {
	var ios []IOMetrics
	lines := strings.Split(output, "\n")

	// Find the second "Device" header (second sample)
	deviceHeaders := 0
	startIdx := -1
	for i, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), "Device") {
			deviceHeaders++
			if deviceHeaders == 2 {
				startIdx = i + 1
				break
			}
		}
	}
	if startIdx == -1 {
		return nil
	}

	for i := startIdx; i < len(lines); i++ {
		fields := strings.Fields(lines[i])
		if len(fields) < 6 {
			continue
		}
		readKB, _ := strconv.ParseFloat(fields[2], 64)
		writeKB, _ := strconv.ParseFloat(fields[3], 64)
		// Last field is typically %util
		util, _ := strconv.ParseFloat(fields[len(fields)-1], 64)
		ios = append(ios, IOMetrics{
			Device:    fields[0],
			ReadKBps:  readKB,
			WriteKBps: writeKB,
			UtilPct:   util,
		})
	}
	return ios
}

func extractNumberBefore(s string, idx int) string {
	sub := strings.TrimSpace(s[:idx])
	lastSpace := strings.LastIndex(sub, " ")
	if lastSpace == -1 {
		return sub
	}
	return sub[lastSpace+1:]
}
