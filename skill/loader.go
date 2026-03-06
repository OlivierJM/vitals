package skill

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/olivierjm/vitals/provider"
)

// MarkdownSkill is a skill defined by a markdown file.
type MarkdownSkill struct {
	name        string
	description string
	commands    []string
	analysis    string // analysis instructions for LLM
}

func (s *MarkdownSkill) Name() string        { return s.name }
func (s *MarkdownSkill) Description() string  { return s.description }

func (s *MarkdownSkill) Run(ctx context.Context, cmd provider.Commander, opts Options) (*Result, error) {
	raw := make(map[string]string)

	for _, command := range s.commands {
		out, err := cmd.RunCommand(ctx, command)
		if err != nil {
			raw[command] = fmt.Sprintf("ERROR: %v\n%s", err, out)
			continue
		}
		raw[command] = out
	}

	return &Result{
		SkillName:  s.name,
		ServerName: opts.ServerName,
		Data:       map[string]string{"analysis_instructions": s.analysis},
		Summary:    fmt.Sprintf("Ran %d commands for skill %q", len(s.commands), s.name),
		Raw:        raw,
	}, nil
}

// AnalysisInstructions returns the analysis section from the markdown for LLM use.
func (s *MarkdownSkill) AnalysisInstructions() string {
	return s.analysis
}

// LoadSkillsFromDir loads all .md files from a directory as MarkdownSkills.
func LoadSkillsFromDir(dir string) ([]Skill, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to read skills directory %s: %w", dir, err)
	}

	var skills []Skill
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		s, err := loadMarkdownSkill(path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to load skill %s: %v\n", path, err)
			continue
		}
		skills = append(skills, s)
	}
	return skills, nil
}

func loadMarkdownSkill(path string) (*MarkdownSkill, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	content := string(data)
	skill := &MarkdownSkill{}

	// Parse the markdown
	var currentSection string
	var commandLines []string
	var analysisLines []string

	for line := range strings.SplitSeq(content, "\n") {
		trimmed := strings.TrimSpace(line)

		// H1 = skill name
		if strings.HasPrefix(trimmed, "# ") && !strings.HasPrefix(trimmed, "## ") {
			skill.name = strings.ToLower(strings.ReplaceAll(
				strings.TrimSpace(strings.TrimPrefix(trimmed, "#")), " ", "-"))
			skill.description = strings.TrimSpace(strings.TrimPrefix(trimmed, "#"))
			continue
		}

		// H2 = section header
		if strings.HasPrefix(trimmed, "## ") {
			currentSection = strings.ToLower(strings.TrimSpace(strings.TrimPrefix(trimmed, "##")))
			continue
		}

		switch currentSection {
		case "commands":
			// Extract commands from list items with backticks
			if strings.HasPrefix(trimmed, "- `") || strings.HasPrefix(trimmed, "* `") {
				cmd := trimmed
				// Remove list marker
				cmd = strings.TrimPrefix(cmd, "- ")
				cmd = strings.TrimPrefix(cmd, "* ")
				// Remove backticks
				cmd = strings.Trim(cmd, "`")
				if cmd != "" {
					commandLines = append(commandLines, cmd)
				}
			}
		case "analysis":
			analysisLines = append(analysisLines, line)
		}
	}

	skill.commands = commandLines
	skill.analysis = strings.TrimSpace(strings.Join(analysisLines, "\n"))

	if skill.name == "" {
		// Fall back to filename
		base := filepath.Base(path)
		skill.name = strings.TrimSuffix(base, ".md")
	}
	if skill.description == "" {
		skill.description = "Custom skill: " + skill.name
	}

	if len(skill.commands) == 0 {
		return nil, fmt.Errorf("no commands found in skill file %s", path)
	}

	return skill, nil
}
