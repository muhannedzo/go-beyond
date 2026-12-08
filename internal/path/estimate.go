package path

import (
	"math"

	"go-beyond/internal/gap"
	"go-beyond/internal/profile"
)

// Estimate tuning knobs. They are deliberately simple and explainable: a base
// effort per step, reduced when the developer is on familiar ground or is
// generally more experienced.
const (
	hoursPerWeek          = 10
	baseTargetHours       = 40
	basePrerequisiteHours = 28
	baseManualHours       = 32
	familiarMultiplier    = 0.75
)

// Estimate summarises how long the remaining path should take.
type Estimate struct {
	TotalHours   int
	Weeks        int
	HoursPerWeek int
}

// estimateRemaining adds up the effort for every step that is not done yet.
func estimateRemaining(steps []Step, p profile.Profile) Estimate {
	exp := experienceMultiplier(p)

	total := 0
	for _, st := range steps {
		if st.Status == StatusDone {
			continue
		}
		total += stepHours(st, exp)
	}

	weeks := 0
	if total > 0 {
		weeks = int(math.Ceil(float64(total) / float64(hoursPerWeek)))
	}
	return Estimate{TotalHours: total, Weeks: weeks, HoursPerWeek: hoursPerWeek}
}

// stepHours estimates the effort for a single step.
func stepHours(st Step, expMultiplier float64) int {
	var base float64
	switch st.Kind {
	case gap.KindPrerequisite:
		base = basePrerequisiteHours
	case gap.KindManual:
		base = baseManualHours
	default:
		base = baseTargetHours
	}

	mult := expMultiplier
	if len(st.BuildsOn) > 0 {
		mult *= familiarMultiplier // the developer already knows a parent skill
	}
	return int(math.Round(base * mult))
}

// experienceMultiplier speeds the estimate up for more experienced developers.
// It uses the average level across the profile (1..5); an empty profile assumes
// a modest 1.2x (a beginner needs a little longer).
func experienceMultiplier(p profile.Profile) float64 {
	if len(p.Skills) == 0 {
		return 1.2
	}
	sum := 0
	for _, s := range p.Skills {
		sum += s.Level
	}
	avg := float64(sum) / float64(len(p.Skills))
	return 1.2 - 0.08*avg
}
