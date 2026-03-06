package openai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/olivierjm/vitals/llm"
)

const defaultModel = "gpt-4o"
const defaultBaseURL = "https://api.openai.com/v1"

// Analyzer implements llm.Analyzer using the OpenAI-compatible chat completions API.
// Works with OpenAI, Azure OpenAI, DigitalOcean Gradient, and other compatible APIs.
type Analyzer struct {
	apiKey  string
	model   string
	baseURL string
}

// New creates a new OpenAI-compatible analyzer.
func New(apiKey, model, baseURL string) *Analyzer {
	if model == "" {
		model = defaultModel
	}
	if baseURL == "" {
		baseURL = defaultBaseURL
	}
	return &Analyzer{apiKey: apiKey, model: model, baseURL: baseURL}
}

func (a *Analyzer) Name() string {
	return "OpenAI (" + a.model + ")"
}

func (a *Analyzer) Analyze(ctx context.Context, req llm.AnalysisRequest) (*llm.AnalysisResponse, error) {
	prompt := llm.BuildPrompt(req)

	body := map[string]any{
		"model": a.model,
		"messages": []map[string]string{
			{"role": "user", "content": prompt},
		},
		"max_tokens": 2048,
	}

	jsonBody, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	url := a.baseURL + "/chat/completions"
	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+a.apiKey)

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
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if len(result.Choices) == 0 {
		return nil, fmt.Errorf("empty response from API")
	}

	return llm.ParseResponse(result.Choices[0].Message.Content), nil
}
