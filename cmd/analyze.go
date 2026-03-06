package cmd

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/olivierjm/vitals/llm"
	"github.com/olivierjm/vitals/llm/anthropic"
	"github.com/olivierjm/vitals/llm/gemini"
	"github.com/olivierjm/vitals/llm/openai"
	"github.com/olivierjm/vitals/provider/ssh"
	"github.com/olivierjm/vitals/skill"
	"github.com/spf13/cobra"
)

var (
	analyzeServer   string
	analyzeSkill    string
	analyzeQuestion string
)

var analyzeCmd = &cobra.Command{
	Use:   "analyze",
	Short: "Collect metrics and analyze with LLM",
	Long:  "Run skills on servers, then send results to an LLM for analysis and recommendations.",
	RunE:  runAnalyze,
}

func init() {
	analyzeCmd.Flags().StringVar(&analyzeServer, "server", "", "target specific server by name")
	analyzeCmd.Flags().StringVar(&analyzeSkill, "skill", "", "run specific skill (comma-separated)")
	analyzeCmd.Flags().StringVar(&analyzeQuestion, "question", "", "ask a specific question about the results")
	rootCmd.AddCommand(analyzeCmd)
}

func runAnalyze(cmd *cobra.Command, args []string) error {
	if cfg == nil || len(cfg.Servers) == 0 {
		return fmt.Errorf("no servers configured. Run 'vitals config init' to generate a sample config")
	}
	if cfg.LLM.APIKey == "" {
		return fmt.Errorf("no LLM API key configured. Add llm.api_key to your config or set the appropriate env var")
	}

	ctx := context.Background()
	renderer := getRenderer()

	// Determine servers
	servers := cfg.Servers
	if analyzeServer != "" {
		servers = cfg.ServersByName(analyzeServer)
		if len(servers) == 0 {
			return fmt.Errorf("server %q not found in config", analyzeServer)
		}
	}

	// Determine skills
	skillNames := cfg.Defaults.Skills
	if analyzeSkill != "" {
		skillNames = strings.Split(analyzeSkill, ",")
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

	// Collect metrics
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

	// Render collected data
	if err := renderer.Render(os.Stdout, results); err != nil {
		return err
	}

	// Run LLM analysis
	analyzer, err := createAnalyzer()
	if err != nil {
		return fmt.Errorf("failed to create LLM analyzer: %w", err)
	}

	fmt.Fprintf(os.Stderr, "\nAnalyzing with %s...\n", analyzer.Name())

	// Collect analysis instructions from any markdown skills
	var skillPrompts []string
	for _, s := range selectedSkills {
		if ms, ok := s.(*skill.MarkdownSkill); ok {
			if instr := ms.AnalysisInstructions(); instr != "" {
				skillPrompts = append(skillPrompts, instr)
			}
		}
	}

	req := llm.AnalysisRequest{
		Results:     results,
		Question:    analyzeQuestion,
		SkillPrompt: strings.Join(skillPrompts, "\n\n"),
	}

	resp, err := analyzer.Analyze(ctx, req)
	if err != nil {
		return fmt.Errorf("LLM analysis failed: %w", err)
	}

	// Print analysis
	fmt.Printf("\n--- Analysis (%s) ---\n", resp.RiskLevel)
	fmt.Println(resp.Summary)

	if len(resp.Recommendations) > 0 {
		fmt.Println("\nRecommendations:")
		for i, rec := range resp.Recommendations {
			fmt.Printf("  %d. [%s] %s\n", i+1, rec.Priority, rec.Action)
		}
	}

	return nil
}

func createAnalyzer() (llm.Analyzer, error) {
	switch cfg.LLM.Provider {
	case "anthropic":
		return anthropic.New(cfg.LLM.APIKey, cfg.LLM.Model), nil
	case "openai":
		return openai.New(cfg.LLM.APIKey, cfg.LLM.Model, cfg.LLM.BaseURL), nil
	case "gemini":
		return gemini.New(cfg.LLM.APIKey, cfg.LLM.Model), nil
	default:
		return nil, fmt.Errorf("unknown LLM provider: %s", cfg.LLM.Provider)
	}
}
