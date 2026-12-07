package agent

import "fmt"

// Fallback produces advice locally, using only the goal and the skill names,
// so the agent feature keeps working when no LLM is available. It is
// deterministic and needs no network access.
func Fallback(in Input) Result {
	res := Result{
		Mode: ModeFallback,
		Summary: fmt.Sprintf(
			"Local plan for %q: %d skill(s) to learn, starting from %s.",
			goalTitle(in), len(in.Missing), firstOr(names(in.Known), "your current foundation"),
		),
		Advice: make([]Advice, 0, len(in.Missing)),
	}

	for _, m := range in.Missing {
		res.Advice = append(res.Advice, Advice{
			SkillID: m.ID,
			Name:    m.Name,
			Insight: fmt.Sprintf(
				"Learn %s in small, deliberate sessions and connect it to what you already know (%s).",
				m.Name, firstOr(names(in.Known), "your existing skills"),
			),
			MiniProject: fmt.Sprintf(
				"Build a tiny, complete project that uses %s end to end, then write down what confused you.",
				m.Name,
			),
		})
	}
	return res
}

func goalTitle(in Input) string {
	if in.GoalTitle == "" {
		return "your goal"
	}
	return in.GoalTitle
}

func names(refs []SkillRef) []string {
	out := make([]string, 0, len(refs))
	for _, r := range refs {
		out = append(out, r.Name)
	}
	return out
}

func firstOr(xs []string, fallback string) string {
	if len(xs) == 0 {
		return fallback
	}
	return xs[0]
}
