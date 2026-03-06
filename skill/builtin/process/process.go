package process

import (
	"context"
	"fmt"
	"strings"

	"github.com/olivierjm/vitals/provider"
	"github.com/olivierjm/vitals/skill"
)

// ProcessData holds parsed process information.
type ProcessData struct {
	TopCPU      []ProcessInfo
	TopMem      []ProcessInfo
	ZombieCount int
}

// ProcessInfo holds information about a single process.
type ProcessInfo struct {
	PID     string
	User    string
	CPU     string
	Mem     string
	Command string
}

// Skill checks top CPU/memory consumers and zombie processes.
type Skill struct{}

func (s *Skill) Name() string        { return "process" }
func (s *Skill) Description() string  { return "Show top CPU/memory consumers and zombie processes" }

func (s *Skill) Run(ctx context.Context, cmd provider.Commander, opts skill.Options) (*skill.Result, error) {
	raw := make(map[string]string)
	var warnings []skill.Warning
	data := ProcessData{}

	// Top CPU consumers
	cpuOut, err := cmd.RunCommand(ctx, "ps aux --sort=-%cpu | head -11")
	if err == nil {
		raw["ps aux --sort=-%cpu"] = cpuOut
		data.TopCPU = parsePS(cpuOut, 10)
	}

	// Top memory consumers
	memOut, err := cmd.RunCommand(ctx, "ps aux --sort=-%mem | head -11")
	if err == nil {
		raw["ps aux --sort=-%mem"] = memOut
		data.TopMem = parsePS(memOut, 10)
	}

	// Zombie count
	zombieOut, err := cmd.RunCommand(ctx, "ps aux | awk '$8 ~ /Z/ {count++} END {print count+0}'")
	if err == nil {
		raw["zombie count"] = zombieOut
		count := 0
		fmt.Sscanf(strings.TrimSpace(zombieOut), "%d", &count)
		data.ZombieCount = count
		if count > 0 {
			warnings = append(warnings, skill.Warning{
				Level:   "warning",
				Message: fmt.Sprintf("%d zombie process(es) detected", count),
			})
		}
	}

	summary := fmt.Sprintf("Top CPU: %d procs | Top Mem: %d procs | Zombies: %d",
		len(data.TopCPU), len(data.TopMem), data.ZombieCount)

	return &skill.Result{
		SkillName:  s.Name(),
		ServerName: opts.ServerName,
		Data:       data,
		Summary:    summary,
		Warnings:   warnings,
		Raw:        raw,
	}, nil
}

// parsePS parses `ps aux` output, skipping the header, returning up to maxLines entries.
func parsePS(output string, maxLines int) []ProcessInfo {
	var procs []ProcessInfo
	first := true
	for line := range strings.SplitSeq(output, "\n") {
		if first {
			first = false
			continue // skip header
		}
		fields := strings.Fields(line)
		if len(fields) < 11 {
			continue
		}
		if len(procs) >= maxLines {
			break
		}
		procs = append(procs, ProcessInfo{
			User:    fields[0],
			PID:     fields[1],
			CPU:     fields[2],
			Mem:     fields[3],
			Command: strings.Join(fields[10:], " "),
		})
	}
	return procs
}
