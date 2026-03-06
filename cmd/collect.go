package cmd

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/olivierjm/vitals/provider/ssh"
	"github.com/olivierjm/vitals/skill"
	"github.com/spf13/cobra"
)

var (
	collectServer string
	collectSkill  string
)

var collectCmd = &cobra.Command{
	Use:   "collect",
	Short: "Run built-in skills and collect server metrics",
	Long:  "Connect to configured servers, run selected skills, and display results.",
	RunE:  runCollect,
}

func init() {
	collectCmd.Flags().StringVar(&collectServer, "server", "", "target specific server by name")
	collectCmd.Flags().StringVar(&collectSkill, "skill", "", "run specific skill (comma-separated)")
	rootCmd.AddCommand(collectCmd)
}

func runCollect(cmd *cobra.Command, args []string) error {
	if cfg == nil || len(cfg.Servers) == 0 {
		return fmt.Errorf("no servers configured. Run 'vitals config init' to generate a sample config")
	}

	ctx := context.Background()
	renderer := getRenderer()

	// Determine which servers to target
	servers := cfg.Servers
	if collectServer != "" {
		servers = cfg.ServersByName(collectServer)
		if len(servers) == 0 {
			return fmt.Errorf("server %q not found in config", collectServer)
		}
	}

	// Determine which skills to run
	skillNames := cfg.Defaults.Skills
	if collectSkill != "" {
		skillNames = strings.Split(collectSkill, ",")
	}
	if len(skillNames) == 0 {
		skillNames = []string{"metrics"}
	}

	var selectedSkills []skill.Skill
	for _, name := range skillNames {
		s := skills.Get(strings.TrimSpace(name))
		if s == nil {
			fmt.Fprintf(os.Stderr, "Warning: skill %q not found, skipping\n", name)
			continue
		}
		selectedSkills = append(selectedSkills, s)
	}
	if len(selectedSkills) == 0 {
		return fmt.Errorf("no valid skills selected")
	}

	// Run skills across servers
	runner := skill.NewRunner(selectedSkills, len(servers))
	var results []*skill.Result

	for _, srv := range servers {
		p := ssh.New(ssh.Config{
			Name:     srv.Name,
			Host:     srv.Host,
			Port:     srv.Port,
			User:     srv.User,
			AuthType: srv.AuthType,
			Password: srv.Password,
			KeyPath:  srv.KeyPath,
		})

		if err := p.Connect(ctx); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to connect to %s: %v\n", srv.Name, err)
			continue
		}

		serverResults, err := runner.RunOnServer(ctx, p, srv.Name)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: error collecting from %s: %v\n", srv.Name, err)
		}
		results = append(results, serverResults...)

		p.Close()
	}

	if len(results) == 0 {
		return fmt.Errorf("no results collected from any server")
	}

	return renderer.Render(os.Stdout, results)
}
