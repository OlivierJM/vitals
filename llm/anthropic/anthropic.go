package anthropic

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/olivierjm/vitals/llm"
)

const defaultModel = "claude-sonnet-4-5-20250929"
const apiURL = "https://api.anthropic.com/v1/messages"

// Analyzer implements llm.Analyzer using the Anthropic Messages API.
type Analyzer struct {
	apiKey string
	model  string
}

// New creates a new Anthropic analyzer.
func New(apiKey, model string) *Analyzer {
	if model == "" {
		model = defaultModel
	}
	return &Analyzer{apiKey: apiKey, model: model}
}

func (a *Analyzer) Name() string {
	return "Anthropic (" + a.model + ")"
}

func (a *Analyzer) Analyze(ctx context.Context, req llm.AnalysisRequest) (*llm.AnalysisResponse, error) {
	prompt := llm.BuildPrompt(req)

	body := map[string]any{
		"model":      a.model,
		"max_tokens": 2048,
		"messages": []map[string]string{
			{"role": "user", "content": prompt},
		},
	}

	jsonBody, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", apiURL, bytes.NewReader(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-api-key", a.apiKey)
	httpReq.Header.Set("anthropic-version", "2023-06-01")

	resp, err := http.DefaultClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("API request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(respBody))
	}

	var result struct {
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if len(result.Content) == 0 {
		return nil, fmt.Errorf("empty response from API")
	}

	return llm.ParseResponse(result.Content[0].Text), nil
}
