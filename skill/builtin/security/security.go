package security

import (
	"context"
	"fmt"
	"strings"

	"github.com/olivierjm/vitals/provider"
	"github.com/olivierjm/vitals/skill"
)

// SecurityData holds parsed security information.
type SecurityData struct {
	OpenPorts    []Port
	FailedLogins int
	SSHConfig    map[string]string
}

// Port represents a listening port.
type Port struct {
	Proto   string
	Address string
	Process string
}

// Skill checks security posture: open ports, failed logins, SSH config.
type Skill struct{}

func (s *Skill) Name() string        { return "security" }
func (s *Skill) Description() string  { return "Check open ports, failed logins, and SSH configuration" }

func (s *Skill) Run(ctx context.Context, cmd provider.Commander, opts skill.Options) (*skill.Result, error) {
	raw := make(map[string]string)
	var warnings []skill.Warning
	data := SecurityData{SSHConfig: make(map[string]string)}

	// Open ports
	ssOut, err := cmd.RunCommand(ctx, "ss -tlnp")
	if err == nil {
		raw["ss -tlnp"] = ssOut
		data.OpenPorts = parsePorts(ssOut)
	}

	// Failed logins
	lastbOut, err := cmd.RunCommand(ctx, "lastb 2>/dev/null | head -20")
	if err == nil {
		raw["lastb"] = lastbOut
		data.FailedLogins = countLines(lastbOut)
		if data.FailedLogins > 10 {
			level := "warning"
			if data.FailedLogins > 50 {
				level = "critical"
			}
			warnings = append(warnings, skill.Warning{
				Level:   level,
				Message: fmt.Sprintf("%d failed login attempts detected", data.FailedLogins),
			})
		}
	}

	// SSH config
	sshOut, err := cmd.RunCommand(ctx, "grep -E 'PermitRoot|PasswordAuth' /etc/ssh/sshd_config 2>/dev/null")
	if err == nil {
		raw["sshd_config"] = sshOut
		data.SSHConfig = parseSSHConfig(sshOut)

		if v, ok := data.SSHConfig["PermitRootLogin"]; ok && v != "no" {
			warnings = append(warnings, skill.Warning{
				Level:   "warning",
				Message: "Root login is permitted via SSH (PermitRootLogin " + v + ")",
			})
		}
		if v, ok := data.SSHConfig["PasswordAuthentication"]; ok && v != "no" {
			warnings = append(warnings, skill.Warning{
				Level:   "info",
				Message: "Password authentication is enabled for SSH",
			})
		}
	}

	summary := fmt.Sprintf("Ports: %d open | Failed logins: %d | SSH config items: %d",
		len(data.OpenPorts), data.FailedLogins, len(data.SSHConfig))

	return &skill.Result{
		SkillName:  s.Name(),
		ServerName: opts.ServerName,
		Data:       data,
		Summary:    summary,
		Warnings:   warnings,
		Raw:        raw,
	}, nil
}

func parsePorts(output string) []Port {
	var ports []Port
	for line := range strings.SplitSeq(output, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 5 || fields[0] == "State" || fields[0] == "Netid" {
			continue
		}
		// ss output: State Recv-Q Send-Q Local_Address:Port Peer_Address:Port Process
		proto := fields[0]
		addr := ""
		process := ""
		if len(fields) >= 4 {
			addr = fields[3]
		}
		if len(fields) >= 6 {
			process = fields[5]
		}
		ports = append(ports, Port{Proto: proto, Address: addr, Process: process})
	}
	return ports
}

func countLines(output string) int {
	output = strings.TrimSpace(output)
	if output == "" {
		return 0
	}
	count := 0
	for line := range strings.SplitSeq(output, "\n") {
		if strings.TrimSpace(line) != "" {
			count++
		}
	}
	return count
}

func parseSSHConfig(output string) map[string]string {
	config := make(map[string]string)
	for line := range strings.SplitSeq(output, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) >= 2 {
			config[parts[0]] = parts[1]
		}
	}
	return config
}

