// Package agent enriches a learning path with tailored advice.
//
// It prefers a real LLM (any OpenAI-compatible chat-completions endpoint) but
// always degrades gracefully: if no API key is configured, the call times out,
// errors, or returns unusable output, it falls back to local, graph-based
// heuristics so the feature keeps working and reports which mode was used.
package agent

import (
	"context"
	"time"
)

// SkillRef is a compact reference to a skill, used in the agent input.
type SkillRef struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Kind string `json:"kind,omitempty"`
}

// Input is everything the agent needs to enrich a path.
type Input struct {
	GoalTitle string     `json:"goal_title"`
	Known     []SkillRef `json:"known"`
	Missing   []SkillRef `json:"missing"`
}

// Advice is per-skill enrichment text.
type Advice struct {
	SkillID     int    `json:"skill_id"`
	Name        string `json:"name"`
	Insight     string `json:"insight"`
	MiniProject string `json:"mini_project"`
}

// Modes reported back to the UI.
const (
	ModeLLM      = "llm"
	ModeFallback = "fallback"
)

// Result is the enriched advice plus how it was produced.
type Result struct {
	Mode    string   `json:"mode"`
	Model   string   `json:"model,omitempty"`
	Summary string   `json:"summary"`
	Advice  []Advice `json:"advice"`
	Reason  string   `json:"reason,omitempty"`
}

// Options tunes a single enrichment run.
type Options struct {
	// SimulateFailure forces the fallback path even when a key is configured,
	// so graceful degradation can be demonstrated on demand.
	SimulateFailure bool
}

// Service orchestrates the LLM-first, fallback-second strategy.
type Service struct {
	client  *Client
	timeout time.Duration
}

// NewService builds a Service from environment configuration.
func NewService() *Service {
	return &Service{
		client:  NewClientFromEnv(),
		timeout: 15 * time.Second,
	}
}

// Mode reports which mode the service will currently use, without calling out.
func (s *Service) Mode() string {
	if s.client.Available() {
		return ModeLLM
	}
	return ModeFallback
}

// Enrich tries the LLM first and falls back to local heuristics on any failure.
// It never returns an error: the caller always gets usable advice.
func (s *Service) Enrich(ctx context.Context, in Input, opts Options) Result {
	if opts.SimulateFailure {
		fb := Fallback(in)
		fb.Reason = "Simulated LLM failure (demo toggle) - using local graph-based advice."
		return fb
	}

	if !s.client.Available() {
		fb := Fallback(in)
		fb.Reason = "No LLM_API_KEY configured - using local graph-based advice."
		return fb
	}

	callCtx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	res, err := s.client.Enrich(callCtx, in)
	if err != nil {
		fb := Fallback(in)
		fb.Reason = "LLM call failed (" + err.Error() + ") - using local graph-based advice."
		return fb
	}

	res.Mode = ModeLLM
	attachIDs(&res, in)
	return res
}

// attachIDs fills in skill IDs on LLM advice by matching advice names back to
// the input, so the UI can correlate advice with path steps.
func attachIDs(res *Result, in Input) {
	byName := make(map[string]int, len(in.Missing))
	for _, m := range in.Missing {
		byName[m.Name] = m.ID
	}
	for i := range res.Advice {
		if res.Advice[i].SkillID != 0 {
			continue
		}
		if id, ok := byName[res.Advice[i].Name]; ok {
			res.Advice[i].SkillID = id
		}
	}
}
