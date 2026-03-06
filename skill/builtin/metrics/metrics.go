package metrics

import (
	"context"
	"fmt"
	"strings"

	"github.com/olivierjm/vitals/provider"
	"github.com/olivierjm/vitals/skill"
)

// Skill collects system metrics: CPU, memory, disk, uptime, network, and I/O.
type Skill struct{}

func (s *Skill) Name() string        { return "metrics" }
func (s *Skill) Description() string  { return "Collect CPU, memory, disk, uptime, network, and I/O metrics" }

func (s *Skill) Run(ctx context.Context, cmd provider.Commander, opts skill.Options) (*skill.Result, error) {
	raw := make(map[string]string)
	var warnings []skill.Warning

	// CPU load
	uptimeOut, err := cmd.RunCommand(ctx, "uptime")
	if err != nil {
		return nil, fmt.Errorf("CPU collection failed: %w", err)
	}
	raw["uptime"] = uptimeOut
	cpu, err := parseLoadAverage(strings.TrimSpace(uptimeOut))
	if err != nil {
		return nil, fmt.Errorf("CPU parse failed: %w", err)
	}

	// CPU core count
	nprocOut, err := cmd.RunCommand(ctx, "nproc")
	if err == nil {
		raw["nproc"] = nprocOut
		if cores, e := parseCoreCount(nprocOut); e == nil {
			cpu.CoreCount = cores
			if cpu.LoadAvg1 > float64(cores) {
				warnings = append(warnings, skill.Warning{
					Level:   "warning",
					Message: fmt.Sprintf("Load average (%.2f) exceeds core count (%d)", cpu.LoadAvg1, cores),
				})
			}
		}
	}

	// Memory
	freeOut, err := cmd.RunCommand(ctx, "free -m")
	if err != nil {
		return nil, fmt.Errorf("memory collection failed: %w", err)
	}
	raw["free -m"] = freeOut
	mem, err := parseMemory(strings.TrimSpace(freeOut))
	if err != nil {
		return nil, fmt.Errorf("memory parse failed: %w", err)
	}
	if mem.UsedPercent > 90 {
		warnings = append(warnings, skill.Warning{
			Level:   "critical",
			Message: fmt.Sprintf("Memory usage at %.1f%%", mem.UsedPercent),
		})
	} else if mem.UsedPercent > 75 {
		warnings = append(warnings, skill.Warning{
			Level:   "warning",
			Message: fmt.Sprintf("Memory usage at %.1f%%", mem.UsedPercent),
		})
	}

	// Disk
	dfOut, err := cmd.RunCommand(ctx, "df -h")
	if err != nil {
		return nil, fmt.Errorf("disk collection failed: %w", err)
	}
	raw["df -h"] = dfOut
	disks, err := parseDisk(strings.TrimSpace(dfOut))
	if err != nil {
		return nil, fmt.Errorf("disk parse failed: %w", err)
	}
	for _, d := range disks {
		if d.UsedPercent > 90 {
			warnings = append(warnings, skill.Warning{
				Level:   "critical",
				Message: fmt.Sprintf("Disk %s at %.0f%% usage", d.MountPoint, d.UsedPercent),
			})
		} else if d.UsedPercent > 80 {
			warnings = append(warnings, skill.Warning{
				Level:   "warning",
				Message: fmt.Sprintf("Disk %s at %.0f%% usage", d.MountPoint, d.UsedPercent),
			})
		}
	}

	// Uptime
	uptimePOut, err := cmd.RunCommand(ctx, "uptime -p")
	if err != nil {
		return nil, fmt.Errorf("uptime collection failed: %w", err)
	}
	raw["uptime -p"] = uptimePOut
	uptime := parseUptime(strings.TrimSpace(uptimePOut))

	snapshot := SystemSnapshot{
		CPU:    cpu,
		Disk:   disks,
		Uptime: uptime,
		Memory: mem,
	}

	// Network (optional - graceful skip)
	netOut, err := cmd.RunCommand(ctx, "cat /proc/net/dev")
	if err == nil {
		raw["cat /proc/net/dev"] = netOut
	}

	// IO stats (optional - graceful skip if iostat not available)
	ioOut, err := cmd.RunCommand(ctx, "iostat -x 1 2")
	if err == nil {
		raw["iostat -x 1 2"] = ioOut
	}

	// Build summary
	summary := fmt.Sprintf(
		"Load: %.2f/%.2f/%.2f | Mem: %d/%dMB (%.0f%%) | Disks: %d | Uptime: %s",
		cpu.LoadAvg1, cpu.LoadAvg5, cpu.LoadAvg15,
		mem.UsedMB, mem.TotalMB, mem.UsedPercent,
		len(disks),
		uptime.RawOutput,
	)

	return &skill.Result{
		SkillName:  s.Name(),
		ServerName: opts.ServerName,
		Data:       snapshot,
		Summary:    summary,
		Warnings:   warnings,
		Raw:        raw,
	}, nil
}
