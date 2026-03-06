package llm

import (
	"context"

	"github.com/olivierjm/vitals/skill"
)

// Analyzer sends skill results to an LLM for analysis.
type Analyzer interface {
	Analyze(ctx context.Context, req AnalysisRequest) (*AnalysisResponse, error)
	Name() string
}

// AnalysisRequest holds the data to send to the LLM.
type AnalysisRequest struct {
	Results     []*skill.Result
	Question    string // user's specific question
	SkillPrompt string // analysis instructions from markdown skill
}

// AnalysisResponse holds the LLM's analysis.
type AnalysisResponse struct {
	Summary         string
	Recommendations []Recommendation
	RiskLevel       string // "healthy", "warning", "critical"
}

// Recommendation is a specific action suggested by the LLM.
type Recommendation struct {
	Priority string // "low", "medium", "high", "critical"
	Action   string
}
