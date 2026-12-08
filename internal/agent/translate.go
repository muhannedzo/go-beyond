package agent

import (
	"context"
	"fmt"
	"strings"
)

// translateStacks resolves the home and target stack keys for an input.
func translateStacks(in TranslateInput) (homeKey, targetKey, homeLabel, targetLabel string) {
	homeKey = detectStack(in.Known)
	targetKey = detectStack(in.Missing)
	if targetKey == "" {
		targetKey = detectStackFromText(in.GoalTitle)
	}
	if targetKey == "" {
		targetKey = "go" // the challenge target, and the safest default.
	}
	return homeKey, targetKey, stackLabel(homeKey), stackLabel(targetKey)
}

// detectStackFromText matches stack signal keywords inside free text such as a
// goal title.
func detectStackFromText(text string) string {
	text = strings.ToLower(text)
	if strings.TrimSpace(text) == "" {
		return ""
	}
	for _, st := range stackOrder {
		for _, sig := range st.signal {
			if strings.Contains(text, sig) {
				return st.key
			}
		}
	}
	return ""
}

// TranslateFallback produces a rule-based mental-model translation locally, so
// the feature keeps working without an LLM. It is deterministic.
func TranslateFallback(in TranslateInput) TranslateResult {
	homeKey, targetKey, homeLabel, targetLabel := translateStacks(in)
	concepts, homeLabel, targetLabel := conceptMap(homeKey, targetKey)

	return TranslateResult{
		Mode:        ModeFallback,
		HomeStack:   homeLabel,
		TargetStack: targetLabel,
		Summary: fmt.Sprintf(
			"Translating your %s mental model onto %s: %d familiar idea(s) that map across.",
			homeLabel, targetLabel, len(concepts),
		),
		Concepts: concepts,
	}
}

// Translate tries the LLM first and falls back to the rule-based mapping on any
// failure. Like Enrich it never returns an error: the caller always gets a
// usable translation plus the mode that produced it.
func (s *Service) Translate(ctx context.Context, in TranslateInput, opts Options) TranslateResult {
	if opts.SimulateFailure {
		fb := TranslateFallback(in)
		fb.Reason = "Simulated LLM failure (demo toggle) - using local rule-based mapping."
		return fb
	}

	if !s.client.Available() {
		fb := TranslateFallback(in)
		fb.Reason = "No LLM_API_KEY configured - using local rule-based mapping."
		return fb
	}

	callCtx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	res, err := s.client.Translate(callCtx, in)
	if err != nil {
		fb := TranslateFallback(in)
		fb.Reason = "LLM call failed (" + err.Error() + ") - using local rule-based mapping."
		return fb
	}

	res.Mode = ModeLLM
	if _, _, homeLabel, targetLabel := translateStacks(in); res.HomeStack == "" || res.TargetStack == "" {
		res.HomeStack, res.TargetStack = homeLabel, targetLabel
	}
	return res
}
