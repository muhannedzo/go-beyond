package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
)

const (
	defaultBaseURL = "https://api.openai.com/v1"
	defaultModel   = "gpt-4o-mini"
)

// Client is a minimal OpenAI-compatible chat-completions client. The same code
// talks to OpenAI, Google Gemini (OpenAI-compatible endpoint), OpenRouter and
// most local servers by changing LLM_BASE_URL only.
type Client struct {
	apiKey  string
	baseURL string
	model   string
	http    *http.Client
}

// NewClientFromEnv builds a Client from LLM_API_KEY, LLM_BASE_URL and LLM_MODEL.
func NewClientFromEnv() *Client {
	return &Client{
		apiKey:  strings.TrimSpace(os.Getenv("LLM_API_KEY")),
		baseURL: strings.TrimRight(envOr("LLM_BASE_URL", defaultBaseURL), "/"),
		model:   envOr("LLM_MODEL", defaultModel),
		http:    &http.Client{},
	}
}

// Available reports whether the client has everything it needs to make a call.
func (c *Client) Available() bool { return c != nil && c.apiKey != "" }

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatRequest struct {
	Model          string        `json:"model"`
	Messages       []chatMessage `json:"messages"`
	Temperature    float64       `json:"temperature"`
	ResponseFormat *responseFmt  `json:"response_format,omitempty"`
}

type responseFmt struct {
	Type string `json:"type"`
}

type chatResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

// Enrich asks the LLM for tailored advice. The context controls the timeout.
func (c *Client) Enrich(ctx context.Context, in Input) (Result, error) {
	payload, err := json.Marshal(chatRequest{
		Model: c.model,
		Messages: []chatMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userPrompt(in)},
		},
		Temperature:    0.4,
		ResponseFormat: &responseFmt{Type: "json_object"},
	})
	if err != nil {
		return Result{}, fmt.Errorf("encode request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/chat/completions", bytes.NewReader(payload))
	if err != nil {
		return Result{}, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.http.Do(req)
	if err != nil {
		return Result{}, fmt.Errorf("call LLM: %w", err)
	}
	defer resp.Body.Close()

	var parsed chatResponse
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return Result{}, fmt.Errorf("decode response: %w", err)
	}
	if parsed.Error != nil {
		return Result{}, fmt.Errorf("LLM error: %s", parsed.Error.Message)
	}
	if resp.StatusCode != http.StatusOK {
		return Result{}, fmt.Errorf("LLM status %d", resp.StatusCode)
	}
	if len(parsed.Choices) == 0 {
		return Result{}, fmt.Errorf("LLM returned no choices")
	}
	return parseContent(parsed.Choices[0].Message.Content, c.model)
}

// Translate asks the LLM for a stack-to-stack mental-model translation. The
// context controls the timeout.
func (c *Client) Translate(ctx context.Context, in TranslateInput) (TranslateResult, error) {
	payload, err := json.Marshal(chatRequest{
		Model: c.model,
		Messages: []chatMessage{
			{Role: "system", Content: translateSystemPrompt},
			{Role: "user", Content: translateUserPrompt(in)},
		},
		Temperature:    0.4,
		ResponseFormat: &responseFmt{Type: "json_object"},
	})
	if err != nil {
		return TranslateResult{}, fmt.Errorf("encode request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/chat/completions", bytes.NewReader(payload))
	if err != nil {
		return TranslateResult{}, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.http.Do(req)
	if err != nil {
		return TranslateResult{}, fmt.Errorf("call LLM: %w", err)
	}
	defer resp.Body.Close()

	var parsed chatResponse
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return TranslateResult{}, fmt.Errorf("decode response: %w", err)
	}
	if parsed.Error != nil {
		return TranslateResult{}, fmt.Errorf("LLM error: %s", parsed.Error.Message)
	}
	if resp.StatusCode != http.StatusOK {
		return TranslateResult{}, fmt.Errorf("LLM status %d", resp.StatusCode)
	}
	if len(parsed.Choices) == 0 {
		return TranslateResult{}, fmt.Errorf("LLM returned no choices")
	}
	return parseTranslateContent(parsed.Choices[0].Message.Content, c.model)
}

type llmPayload struct {
	Summary string   `json:"summary"`
	Advice  []Advice `json:"advice"`
}

type llmTranslatePayload struct {
	Summary  string    `json:"summary"`
	Concepts []Concept `json:"concepts"`
}

// parseTranslateContent tolerates fenced code blocks and validates the shape.
func parseTranslateContent(content, model string) (TranslateResult, error) {
	content = strings.TrimSpace(content)
	content = strings.TrimPrefix(content, "```json")
	content = strings.TrimPrefix(content, "```")
	content = strings.TrimSuffix(content, "```")
	content = strings.TrimSpace(content)

	var payload llmTranslatePayload
	if err := json.Unmarshal([]byte(content), &payload); err != nil {
		return TranslateResult{}, fmt.Errorf("parse LLM JSON: %w", err)
	}
	if len(payload.Concepts) == 0 {
		return TranslateResult{}, fmt.Errorf("LLM returned no concepts")
	}
	return TranslateResult{Model: model, Summary: payload.Summary, Concepts: payload.Concepts}, nil
}

// parseContent tolerates fenced code blocks and validates the JSON shape.
func parseContent(content, model string) (Result, error) {
	content = strings.TrimSpace(content)
	content = strings.TrimPrefix(content, "```json")
	content = strings.TrimPrefix(content, "```")
	content = strings.TrimSuffix(content, "```")
	content = strings.TrimSpace(content)

	var payload llmPayload
	if err := json.Unmarshal([]byte(content), &payload); err != nil {
		return Result{}, fmt.Errorf("parse LLM JSON: %w", err)
	}
	if payload.Summary == "" && len(payload.Advice) == 0 {
		return Result{}, fmt.Errorf("LLM returned empty advice")
	}
	return Result{Model: model, Summary: payload.Summary, Advice: payload.Advice}, nil
}

const systemPrompt = `You are a pragmatic senior engineer coaching a developer who is moving into an unfamiliar stack.
Given their goal and the skills they still need, write concise, encouraging, concrete advice.
Focus on how each new skill connects to what they already know, and suggest one small project per skill.
Reply with ONLY a JSON object of this exact shape, no prose and no markdown:
{"summary":"one or two sentences","advice":[{"name":"<exact skill name from the list>","insight":"1-2 sentences","mini_project":"one concrete mini project"}]}`

func userPrompt(in Input) string {
	known := make([]string, 0, len(in.Known))
	for _, k := range in.Known {
		known = append(known, k.Name)
	}
	missing := make([]string, 0, len(in.Missing))
	for _, m := range in.Missing {
		missing = append(missing, m.Name)
	}
	b, _ := json.Marshal(map[string]any{
		"goal":           in.GoalTitle,
		"known_skills":   known,
		"missing_skills": missing,
	})
	return string(b)
}

const translateSystemPrompt = `You help an experienced developer transfer their mental model from a familiar stack onto a new one.
Given the skills they already know (home stack) and the skills they still need (target stack), list the key concept mappings: what the familiar idea becomes in the new stack and what actually changes.
Be concrete and name the real tools and idioms. Prefer 6-10 mappings.
Reply with ONLY a JSON object of this exact shape, no prose and no markdown:
{"summary":"one or two sentences","concepts":[{"home":"familiar concept","target":"its analogue in the target stack","explanation":"1-2 sentences on what changes"}]}`

func translateUserPrompt(in TranslateInput) string {
	known := make([]string, 0, len(in.Known))
	for _, k := range in.Known {
		known = append(known, k.Name)
	}
	missing := make([]string, 0, len(in.Missing))
	for _, m := range in.Missing {
		missing = append(missing, m.Name)
	}
	b, _ := json.Marshal(map[string]any{
		"goal":              in.GoalTitle,
		"home_stack_skills": known,
		"target_stack_skills": missing,
	})
	return string(b)
}

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}
