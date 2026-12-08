// Package path turns a gap analysis into an ordered, step-by-step learning
// path and tracks progress against it. Because the path is recomputed from the
// current profile and gap on every request, it adapts automatically when the
// developer adds skills, changes the goal, or completes a step.
package path

import (
	"strings"

	"go-beyond/internal/gap"
	"go-beyond/internal/graph"
	"go-beyond/internal/profile"
)

// Step statuses.
const (
	StatusDone    = "done"
	StatusNext    = "next"
	StatusPending = "pending"
)

// Step is a single milestone on the learning path.
type Step struct {
	SkillID   int      `json:"skill_id"`
	Name      string   `json:"name"`
	Order     int      `json:"order"`
	Depth     int      `json:"depth"`
	Kind      string   `json:"kind"`
	Status    string   `json:"status"`
	Rationale string   `json:"rationale"`
	BuildsOn  []string `json:"builds_on"`
}

// Path is the ordered plan that closes the current gap.
type Path struct {
	GoalTitle      string `json:"goal_title"`
	Steps          []Step `json:"steps"`
	NextStep       *Step  `json:"next_step,omitempty"`
	DoneCount      int    `json:"done_count"`
	TotalSteps     int    `json:"total_steps"`
	EstimatedHours int    `json:"estimated_hours"`
	EstimatedWeeks int    `json:"estimated_weeks"`
	HoursPerWeek   int    `json:"hours_per_week"`
}

// Generate builds a learning path from the current gap and completion state.
func Generate(g *graph.Graph, p profile.Profile) Path {
	analyzed := gap.Analyze(g, p)
	out := Path{GoalTitle: analyzed.GoalTitle, Steps: make([]Step, 0, len(analyzed.Missing))}

	for i, item := range analyzed.Missing {
		step := Step{
			SkillID:   item.SkillID,
			Name:      item.Name,
			Order:     i + 1,
			Depth:     item.Depth,
			Kind:      item.Kind,
			Status:    StatusPending,
			Rationale: rationaleFor(g, p, item),
			BuildsOn:  knownAncestors(g, p, item.SkillID),
		}
		if p.IsCompleted(item.SkillID) {
			step.Status = StatusDone
			out.DoneCount++
		}
		out.Steps = append(out.Steps, step)
	}

	// The first step that is not done becomes "next".
	for i := range out.Steps {
		if out.Steps[i].Status != StatusDone {
			next := out.Steps[i]
			next.Status = StatusNext
			out.NextStep = &next
			break
		}
	}

	out.TotalSteps = len(out.Steps)

	est := estimateRemaining(out.Steps, p)
	out.EstimatedHours = est.TotalHours
	out.EstimatedWeeks = est.Weeks
	out.HoursPerWeek = est.HoursPerWeek
	return out
}

// rationaleFor explains, in the developer's own context, why a step matters.
func rationaleFor(g *graph.Graph, p profile.Profile, item gap.Item) string {
	if known := knownAncestors(g, p, item.SkillID); len(known) > 0 {
		return "Builds on " + joinComma(known) + ", which you already know."
	}
	switch item.Kind {
	case gap.KindPrerequisite:
		return "Foundation you need before " + item.RequiredBy + "."
	case gap.KindManual:
		return "Skill you added to your gap list by hand."
	default:
		return "Core skill required for your goal."
	}
}

// knownAncestors returns the names of ancestors the developer already has.
func knownAncestors(g *graph.Graph, p profile.Profile, skillID int) []string {
	var known []string
	for _, anc := range g.Ancestors(skillID) {
		if p.HasSkill(anc.ID) {
			known = append(known, anc.Name)
		}
	}
	return known
}

func joinComma(items []string) string {
	return strings.Join(items, ", ")
}
