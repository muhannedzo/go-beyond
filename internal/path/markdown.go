package path

import (
	"fmt"
	"strings"

	"go-beyond/internal/graph"
	"go-beyond/internal/profile"
)

// Markdown renders the current learning path as a portable Markdown roadmap,
// so a developer can keep it in their notes or commit it alongside their work.
func Markdown(g *graph.Graph, p profile.Profile) string {
	plan := Generate(g, p)
	est := estimateRemaining(plan.Steps, p)

	title := plan.GoalTitle
	if title == "" {
		title = "My learning goal"
	}

	var b strings.Builder
	fmt.Fprintf(&b, "# Learning path: %s\n\n", title)
	fmt.Fprintf(&b, "**Progress:** %d/%d steps complete\n\n", plan.DoneCount, plan.TotalSteps)
	fmt.Fprintf(&b, "**Estimated time to goal:** ~%d week(s) (%d h at %d h/week)\n\n",
		est.Weeks, est.TotalHours, est.HoursPerWeek)

	if plan.NextStep != nil {
		fmt.Fprintf(&b, "## Next step\n\n- **%s** — %s\n\n", plan.NextStep.Name, plan.NextStep.Rationale)
	}

	b.WriteString("## Steps\n\n")
	if len(plan.Steps) == 0 {
		b.WriteString("_No open steps. You are ready for this goal._\n")
		return b.String()
	}
	for _, st := range plan.Steps {
		box := " "
		if st.Status == StatusDone {
			box = "x"
		}
		fmt.Fprintf(&b, "- [%s] **%s** _(%s)_ — %s\n", box, st.Name, st.Kind, st.Rationale)
	}
	b.WriteString("\n")

	if known := knownSkillNames(g, p); len(known) > 0 {
		fmt.Fprintf(&b, "## Skills you already have\n\n%s\n", strings.Join(known, ", "))
	}
	return b.String()
}

func knownSkillNames(g *graph.Graph, p profile.Profile) []string {
	out := make([]string, 0, len(p.Skills))
	for _, sl := range p.Skills {
		if s, ok := g.Get(sl.SkillID); ok {
			out = append(out, s.Name)
		}
	}
	return out
}
