package gap

import (
	"testing"

	"go-beyond/internal/graph"
	"go-beyond/internal/profile"
)

const testGraph = `[
  {"id": 7,  "name": "JavaScript", "parent_id": null},
  {"id": 26, "name": "TypeScript", "parent_id": 7},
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

func names(items []Item) []string {
	out := make([]string, 0, len(items))
	for _, it := range items {
		out = append(out, it.Name)
	}
	return out
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestAnalyzeSurfacesTargetsAndDedupedPrerequisites(t *testing.T) {
	g := newGraph(t)
	p := profile.Profile{
		Goal: profile.Goal{Title: "React dev", TargetSkills: []int{9, 26}},
	}

	res := Analyze(g, p)

	// JavaScript is a missing ancestor of both targets and must appear once,
	// ordered first because it is shallower (depth 0).
	want := []string{"JavaScript", "React.js", "TypeScript"}
	if got := names(res.Missing); !equalStrings(got, want) {
		t.Fatalf("missing = %v, want %v", got, want)
	}
	if res.Missing[0].Kind != KindPrerequisite {
		t.Fatalf("JavaScript kind = %q, want %q", res.Missing[0].Kind, KindPrerequisite)
	}
	for _, it := range res.Missing {
		if it.Name == "JavaScript" && it.RequiredBy == "" {
			t.Fatalf("prerequisite should record which target required it")
		}
	}
}

func TestAnalyzeRespectsKnownSkills(t *testing.T) {
	g := newGraph(t)
	p := profile.Profile{
		Skills: []profile.SkillLevel{{SkillID: 7, Level: 3, Years: 2}},
		Goal:   profile.Goal{Title: "React dev", TargetSkills: []int{9, 26, 7}},
	}

	res := Analyze(g, p)

	// JavaScript is known, so it is neither missing nor a prerequisite.
	if got := names(res.Missing); !equalStrings(got, []string{"React.js", "TypeScript"}) {
		t.Fatalf("missing = %v, want [React.js TypeScript]", got)
	}
	if got := names(res.Covered); !equalStrings(got, []string{"JavaScript"}) {
		t.Fatalf("covered = %v, want [JavaScript]", got)
	}
}

func TestAnalyzeAppliesManualOverrides(t *testing.T) {
	g := newGraph(t)
	p := profile.Profile{
		Goal:         profile.Goal{Title: "React dev", TargetSkills: []int{9}},
		GapOverrides: profile.Overrides{Added: []int{26}, Removed: []int{9}},
	}

	res := Analyze(g, p)

	// React.js was removed by hand; TypeScript was added by hand.
	got := names(res.Missing)
	for _, n := range got {
		if n == "React.js" {
			t.Fatalf("React.js should have been removed, got %v", got)
		}
	}
	if !equalStrings(got, []string{"TypeScript"}) {
		t.Fatalf("missing = %v, want [TypeScript]", got)
	}
	if !res.Missing[0].Manual || res.Missing[0].Kind != KindManual {
		t.Fatalf("TypeScript should be a manual item, got %+v", res.Missing[0])
	}
}
