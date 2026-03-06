package output

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	skmetrics "github.com/olivierjm/vitals/skill/builtin/metrics"

	"github.com/olivierjm/vitals/skill"
	"github.com/olivierjm/vitals/skill/builtin/process"
	"github.com/olivierjm/vitals/skill/builtin/security"
)

// ANSI color codes
const (
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorCyan   = "\033[36m"
	colorBold   = "\033[1m"
)

// TableRenderer renders results as ANSI-colored tables.
type TableRenderer struct{}

func (t *TableRenderer) Render(w io.Writer, results []*skill.Result) error {
	for _, r := range results {
		fmt.Fprintf(w, "\n%s%s=== %s @ %s ===%s\n", colorBold, colorCyan, r.SkillName, r.ServerName, colorReset)

		switch data := r.Data.(type) {
		case skmetrics.SystemSnapshot:
			t.renderMetrics(w, data)
		case security.SecurityData:
			t.renderSecurity(w, data)
		case process.ProcessData:
			t.renderProcess(w, data)
		default:
			// Generic output for markdown skills or unknown data
			fmt.Fprintf(w, "Summary: %s\n", r.Summary)
			if len(r.Raw) > 0 {
				for cmd, out := range r.Raw {
					fmt.Fprintf(w, "\n%s$ %s%s\n%s", colorCyan, cmd, colorReset, out)
				}
			}
		}

		// Render warnings
		if len(r.Warnings) > 0 {
			fmt.Fprintf(w, "\n%sWarnings:%s\n", colorBold, colorReset)
			for _, warn := range r.Warnings {
				color := colorYellow
				if warn.Level == "critical" {
					color = colorRed
				} else if warn.Level == "info" {
					color = colorGreen
				}
				fmt.Fprintf(w, "  %s[%s]%s %s\n", color, strings.ToUpper(warn.Level), colorReset, warn.Message)
			}
		}
	}
	return nil
}

func (t *TableRenderer) renderMetrics(w io.Writer, s skmetrics.SystemSnapshot) {
	// CPU
	fmt.Fprintf(w, "\n%sCPU Load Averages:%s\n", colorBold, colorReset)
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintf(tw, "  1 min\t5 min\t15 min\tCores\n")
	loadColor := colorGreen
	if s.CPU.CoreCount > 0 && s.CPU.LoadAvg1 > float64(s.CPU.CoreCount) {
		loadColor = colorRed
	} else if s.CPU.CoreCount > 0 && s.CPU.LoadAvg1 > float64(s.CPU.CoreCount)*0.8 {
		loadColor = colorYellow
	}
	cores := "-"
	if s.CPU.CoreCount > 0 {
		cores = fmt.Sprintf("%d", s.CPU.CoreCount)
	}
	fmt.Fprintf(tw, "  %s%.2f%s\t%.2f\t%.2f\t%s\n", loadColor, s.CPU.LoadAvg1, colorReset, s.CPU.LoadAvg5, s.CPU.LoadAvg15, cores)
	tw.Flush()

	// Memory
	fmt.Fprintf(w, "\n%sMemory:%s\n", colorBold, colorReset)
	memBar := progressBar(s.Memory.UsedPercent, 30)
	fmt.Fprintf(w, "  %s %d/%d MB (%.0f%%)\n", memBar, s.Memory.UsedMB, s.Memory.TotalMB, s.Memory.UsedPercent)

	// Disk
	fmt.Fprintf(w, "\n%sDisk Usage:%s\n", colorBold, colorReset)
	tw = tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintf(tw, "  Filesystem\tMount\tSize\tUsed\tAvail\tUsage\n")
	for _, d := range s.Disk {
		bar := progressBar(d.UsedPercent, 20)
		fmt.Fprintf(tw, "  %s\t%s\t%.1fG\t%.1fG\t%.1fG\t%s %.0f%%\n",
			d.Filesystem, d.MountPoint, d.TotalGB, d.UsedGB, d.AvailableGB, bar, d.UsedPercent)
	}
	tw.Flush()

	// Uptime
	fmt.Fprintf(w, "\n%sUptime:%s %s\n", colorBold, colorReset, s.Uptime.RawOutput)
}

func (t *TableRenderer) renderSecurity(w io.Writer, data security.SecurityData) {
	if len(data.OpenPorts) > 0 {
		fmt.Fprintf(w, "\n%sOpen Ports:%s\n", colorBold, colorReset)
		tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
		fmt.Fprintf(tw, "  Proto\tAddress\tProcess\n")
		for _, p := range data.OpenPorts {
			fmt.Fprintf(tw, "  %s\t%s\t%s\n", p.Proto, p.Address, p.Process)
		}
		tw.Flush()
	}

	if data.FailedLogins > 0 {
		color := colorYellow
		if data.FailedLogins > 50 {
			color = colorRed
		}
		fmt.Fprintf(w, "\n%sFailed Login Attempts:%s %s%d%s\n", colorBold, colorReset, color, data.FailedLogins, colorReset)
	}

	if len(data.SSHConfig) > 0 {
		fmt.Fprintf(w, "\n%sSSH Config:%s\n", colorBold, colorReset)
		for k, v := range data.SSHConfig {
			fmt.Fprintf(w, "  %s: %s\n", k, v)
		}
	}
}

func (t *TableRenderer) renderProcess(w io.Writer, data process.ProcessData) {
	if len(data.TopCPU) > 0 {
		fmt.Fprintf(w, "\n%sTop CPU Consumers:%s\n", colorBold, colorReset)
		tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
		fmt.Fprintf(tw, "  PID\tUser\tCPU%%\tMem%%\tCommand\n")
		for _, p := range data.TopCPU {
			fmt.Fprintf(tw, "  %s\t%s\t%s\t%s\t%s\n", p.PID, p.User, p.CPU, p.Mem, p.Command)
		}
		tw.Flush()
	}

	if len(data.TopMem) > 0 {
		fmt.Fprintf(w, "\n%sTop Memory Consumers:%s\n", colorBold, colorReset)
		tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
		fmt.Fprintf(tw, "  PID\tUser\tCPU%%\tMem%%\tCommand\n")
		for _, p := range data.TopMem {
			fmt.Fprintf(tw, "  %s\t%s\t%s\t%s\t%s\n", p.PID, p.User, p.CPU, p.Mem, p.Command)
		}
		tw.Flush()
	}

	if data.ZombieCount > 0 {
		fmt.Fprintf(w, "\n%sZombie Processes:%s %s%d%s\n", colorBold, colorReset, colorRed, data.ZombieCount, colorReset)
	}
}

// progressBar renders a colored progress bar like [========  ] 82%
func progressBar(percent float64, width int) string {
	if percent < 0 {
		percent = 0
	}
	if percent > 100 {
		percent = 100
	}

	filled := int(percent / 100 * float64(width))
	empty := width - filled

	color := colorGreen
	if percent > 90 {
		color = colorRed
	} else if percent > 75 {
		color = colorYellow
	}

	return fmt.Sprintf("%s[%s%s]%s",
		color,
		strings.Repeat("=", filled),
		strings.Repeat(" ", empty),
		colorReset,
	)
}
