package agent

import (
	"context"
	"strings"
	"testing"
)

func sampleInput() Input {
	return Input{
		GoalTitle: "Backend Developer (Go)",
		Known:     []SkillRef{{ID: 1, Name: "PHP"}},
		Missing:   []SkillRef{{ID: 52, Name: "Golang"}, {ID: 13, Name: "Docker"}},
	}
}

func TestFallbackProducesOneAdvicePerMissingSkill(t *testing.T) {
	res := Fallback(sampleInput())

	if res.Mode != ModeFallback {
		t.Fatalf("mode = %q, want %q", res.Mode, ModeFallback)
	}
	if res.Summary == "" {
		t.Fatalf("summary should not be empty")
	}
	if len(res.Advice) != 2 {
		t.Fatalf("advice count = %d, want 2", len(res.Advice))
	}
	if res.Advice[0].SkillID != 52 || res.Advice[0].Name != "Golang" {
		t.Fatalf("first advice = %+v, want Golang (id 52)", res.Advice[0])
	}
	if res.Advice[0].Insight == "" || res.Advice[0].MiniProject == "" {
		t.Fatalf("advice should include insight and mini project")
	}
}

func TestServiceEnrichSimulatedFailureUsesFallback(t *testing.T) {
	s := NewService() // no key needed: simulation short-circuits before any call
	res := s.Enrich(context.Background(), sampleInput(), Options{SimulateFailure: true})

	if res.Mode != ModeFallback {
		t.Fatalf("mode = %q, want %q", res.Mode, ModeFallback)
	}
	if !strings.Contains(strings.ToLower(res.Reason), "simulated") {
		t.Fatalf("reason = %q, want it to mention the simulated failure", res.Reason)
	}
	if len(res.Advice) != 2 {
		t.Fatalf("advice count = %d, want 2", len(res.Advice))
	}
}
