package path

import (
	"strings"
	"testing"

	"go-beyond/internal/graph"
	"go-beyond/internal/profile"
)

const testGraph = `[
  {"id": 7,  "name": "JavaScript", "parent_id": null},
  {"id": 9,  "name": "React.js",   "parent_id": 7}
]`

func newGraph(t *testing.T) *graph.Graph {
	t.Helper()
	g, err := graph.Parse([]byte(testGraph))
	if err != nil {
		t.Fatalf("parse graph: %v", err)
	}
	return g
}

func TestGenerateOrderAndNextStep(t *testing.T) {
	g := newGraph(t)
	p := profile.Profile{Goal: profile.Goal{Title: "React", TargetSkills: []int{9}}}

	plan := Generate(g, p)

	if plan.TotalSteps != 2 {
		t.Fatalf("total steps = %d, want 2 (JavaScript prerequisite + React.js)", plan.TotalSteps)
	}
	if plan.NextStep == nil || plan.NextStep.Name != "JavaScript" {
		t.Fatalf("next step = %+v, want JavaScript first", plan.NextStep)
	}
	if plan.EstimatedHours <= 0 || plan.EstimatedWeeks <= 0 {
		t.Fatalf("estimate should be positive, got %dh / %dw", plan.EstimatedHours, plan.EstimatedWeeks)
	}
}

func TestGenerateTracksCompletion(t *testing.T) {
	g := newGraph(t)
	p := profile.Profile{
		Goal:      profile.Goal{Title: "React", TargetSkills: []int{9}},
		Completed: []int{7},
	}

	plan := Generate(g, p)

	if plan.DoneCount != 1 {
		t.Fatalf("done count = %d, want 1", plan.DoneCount)
	}
	if plan.NextStep == nil || plan.NextStep.Name != "React.js" {
		t.Fatalf("next step = %+v, want React.js", plan.NextStep)
	}
}

func TestMarkdownIncludesGoalAndSteps(t *testing.T) {
	g := newGraph(t)
	p := profile.Profile{Goal: profile.Goal{Title: "React", TargetSkills: []int{9}}}

	md := Markdown(g, p)

	for _, want := range []string{"# Learning path: React", "## Steps", "JavaScript", "React.js"} {
		if !strings.Contains(md, want) {
			t.Fatalf("markdown missing %q:\n%s", want, md)
		}
	}
}
