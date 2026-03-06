package llm

import (
	"fmt"
	"strings"
)

// BuildPrompt converts skill results into a structured prompt for the LLM.
func BuildPrompt(req AnalysisRequest) string {
	var sb strings.Builder

	sb.WriteString("You are a server health analysis expert. Analyze the following server metrics and provide actionable recommendations.\n\n")

	// Include skill analysis instructions if available
	if req.SkillPrompt != "" {
		sb.WriteString("## Skill Analysis Instructions\n")
		sb.WriteString(req.SkillPrompt)
		sb.WriteString("\n\n")
	}

	// Include results from each skill/server
	for _, r := range req.Results {
		sb.WriteString(fmt.Sprintf("## Server: %s | Skill: %s\n", r.ServerName, r.SkillName))
		sb.WriteString(fmt.Sprintf("Summary: %s\n", r.Summary))

		if len(r.Warnings) > 0 {
			sb.WriteString("Warnings:\n")
			for _, w := range r.Warnings {
				sb.WriteString(fmt.Sprintf("  - [%s] %s\n", w.Level, w.Message))
			}
		}

		if len(r.Raw) > 0 {
			sb.WriteString("\nRaw command outputs:\n")
			for cmd, out := range r.Raw {
				sb.WriteString(fmt.Sprintf("```\n$ %s\n%s\n```\n", cmd, out))
			}
		}
		sb.WriteString("\n")
	}

	// User question
	if req.Question != "" {
		sb.WriteString(fmt.Sprintf("## User Question\n%s\n\n", req.Question))
	}

	sb.WriteString(`## Response Format
Respond with:
1. A brief overall summary (2-3 sentences)
2. An overall risk level: "healthy", "warning", or "critical"
3. Specific, actionable recommendations with priority levels ("low", "medium", "high", "critical")

Format your response exactly as:
RISK_LEVEL: <level>
SUMMARY: <summary>
RECOMMENDATIONS:
- [<priority>] <action>
- [<priority>] <action>
`)

	return sb.String()
}

// ParseResponse extracts structured data from LLM response text.
func ParseResponse(text string) *AnalysisResponse {
	resp := &AnalysisResponse{RiskLevel: "unknown"}

	for line := range strings.SplitSeq(text, "\n") {
		line = strings.TrimSpace(line)

		if strings.HasPrefix(line, "RISK_LEVEL:") {
			resp.RiskLevel = strings.TrimSpace(strings.TrimPrefix(line, "RISK_LEVEL:"))
			continue
		}

		if strings.HasPrefix(line, "SUMMARY:") {
			resp.Summary = strings.TrimSpace(strings.TrimPrefix(line, "SUMMARY:"))
			continue
		}

		if strings.HasPrefix(line, "- [") {
			// Parse recommendation: - [priority] action
			rest := strings.TrimPrefix(line, "- [")
			closeBracket := strings.Index(rest, "]")
			if closeBracket > 0 {
				priority := rest[:closeBracket]
				action := strings.TrimSpace(rest[closeBracket+1:])
				resp.Recommendations = append(resp.Recommendations, Recommendation{
					Priority: priority,
					Action:   action,
				})
			}
		}
	}

	// If structured parsing didn't find a summary, use the full text
	if resp.Summary == "" {
		resp.Summary = text
	}

	return resp
}
