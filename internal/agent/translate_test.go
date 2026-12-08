package agent

import (
	"context"
	"strings"
	"testing"
)

func TestTranslateFallbackMapsPHPToGo(t *testing.T) {
	in := TranslateInput{
		GoalTitle: "Backend Developer (Go)",
		Known:     []SkillRef{{ID: 1, Name: "PHP"}, {ID: 4, Name: "Laravel"}},
		Missing:   []SkillRef{{ID: 52, Name: "Golang"}, {ID: 377, Name: "REST API"}},
	}
	res := TranslateFallback(in)

	if res.Mode != ModeFallback {
		t.Fatalf("mode = %q, want %q", res.Mode, ModeFallback)
	}
	if !strings.Contains(res.HomeStack, "PHP") {
		t.Fatalf("home stack = %q, want it to mention PHP", res.HomeStack)
	}
	if !strings.Contains(res.TargetStack, "Go") {
		t.Fatalf("target stack = %q, want it to mention Go", res.TargetStack)
	}
	if res.Summary == "" {
		t.Fatalf("summary should not be empty")
	}
	if len(res.Concepts) == 0 {
		t.Fatalf("expected concept mappings")
	}

	var foundEloquent bool
	for _, c := range res.Concepts {
		if c.Home == "" || c.Target == "" || c.Explanation == "" {
			t.Fatalf("concept has empty field: %+v", c)
		}
		if strings.Contains(c.Home, "Eloquent") {
			foundEloquent = true
		}
	}
	if !foundEloquent {
		t.Fatalf("expected an Eloquent mapping for a PHP home stack, got %+v", res.Concepts)
	}
}

func TestTranslateFallsBackToGoForUnknownHomeStack(t *testing.T) {
	res := TranslateFallback(TranslateInput{
		Known:   []SkillRef{{ID: 9999, Name: "COBOL"}},
		Missing: []SkillRef{{ID: 52, Name: "Golang"}},
	})
	if !strings.Contains(res.TargetStack, "Go") {
		t.Fatalf("target stack = %q, want Go", res.TargetStack)
	}
	// The universal Go mapping should still be produced.
	var foundModules bool
	for _, c := range res.Concepts {
		if strings.Contains(c.Target, "go.mod") {
			foundModules = true
		}
	}
	if !foundModules {
		t.Fatalf("expected the universal Go mapping, got %+v", res.Concepts)
	}
}

func TestServiceTranslateSimulatedFailureUsesFallback(t *testing.T) {
	s := NewService() // no key needed: simulation short-circuits before any call
	res := s.Translate(context.Background(), TranslateInput{
		Known:   []SkillRef{{ID: 7, Name: "JavaScript"}},
		Missing: []SkillRef{{ID: 52, Name: "Golang"}},
	}, Options{SimulateFailure: true})

	if res.Mode != ModeFallback {
		t.Fatalf("mode = %q, want %q", res.Mode, ModeFallback)
	}
	if !strings.Contains(strings.ToLower(res.Reason), "simulated") {
		t.Fatalf("reason = %q, want it to mention the simulated failure", res.Reason)
	}
	if len(res.Concepts) == 0 {
		t.Fatalf("expected fallback concepts")
	}
}
