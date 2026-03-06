package cmd

import (
	"fmt"
	"os"

	"github.com/olivierjm/vitals/config"
	"github.com/olivierjm/vitals/output"
	"github.com/olivierjm/vitals/skill"
	skmetrics "github.com/olivierjm/vitals/skill/builtin/metrics"
	"github.com/olivierjm/vitals/skill/builtin/process"
	"github.com/olivierjm/vitals/skill/builtin/security"
	"github.com/spf13/cobra"
)

var (
	cfgFile    string
	cfg        *config.Config
	skills     *skill.Registry
	outputFlag string
)

var rootCmd = &cobra.Command{
	Use:   "vitals",
	Short: "Server health monitoring agent",
	Long:  "Vitals is a lightweight server health monitoring tool that collects metrics, runs security checks, and provides LLM-powered analysis.",
}

// Execute runs the root command.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig, initSkills)
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is ~/.vitals.yaml)")
	rootCmd.PersistentFlags().StringVarP(&outputFlag, "output", "o", "", "output format: table, json (default from config)")
}

func initConfig() {
	var path string
	if cfgFile != "" {
		path = cfgFile
	} else if found, ok := config.FindConfig(); ok {
		path = found
	} else {
		// No config file; use empty config with defaults
		cfg = &config.Config{
			Defaults: config.Defaults{Output: "table", Skills: []string{"metrics"}},
		}
		return
	}

	var err error
	cfg, err = config.Load(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading config: %v\n", err)
		os.Exit(1)
	}
}

func initSkills() {
	skills = skill.NewRegistry()
	skills.Register(&skmetrics.Skill{})
	skills.Register(&security.Skill{})
	skills.Register(&process.Skill{})

	// Load custom markdown skills if config is available
	if cfg != nil && cfg.SkillsDir != "" {
		loaded, _ := skill.LoadSkillsFromDir(cfg.SkillsDir)
		for _, s := range loaded {
			skills.Register(s)
		}
	}
}

func getOutputFormat() string {
	if outputFlag != "" {
		return outputFlag
	}
	if cfg != nil && cfg.Defaults.Output != "" {
		return cfg.Defaults.Output
	}
	return "table"
}

func getRenderer() output.Renderer {
	switch getOutputFormat() {
	case "json":
		return &output.JSONRenderer{}
	default:
		return &output.TableRenderer{}
	}
}
