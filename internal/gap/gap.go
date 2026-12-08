// Package gap compares a developer's profile against their goal, using the
// skill graph to surface both the missing target skills and the missing
// prerequisites that lead to them.
package gap

import (
	"sort"

	"go-beyond/internal/graph"
	"go-beyond/internal/profile"
)

// Kinds classify why a skill appears in the gap list.
const (
	KindTarget       = "target"       // explicitly required by the goal
	KindPrerequisite = "prerequisite" // a missing ancestor of a target skill
	KindManual       = "manual"       // added by the user by hand
)

// Item is a single skill the developer still needs to acquire.
type Item struct {
	SkillID    int    `json:"skill_id"`
	Name       string `json:"name"`
	Kind       string `json:"kind"`
	RequiredBy string `json:"required_by,omitempty"`
	Current    int    `json:"current_level"`
	Required   int    `json:"required_level"`
	Depth      int    `json:"depth"`
	Manual     bool   `json:"manual"`
}

// Result is the outcome of a gap analysis.
type Result struct {
	GoalTitle string `json:"goal_title"`
	Missing   []Item `json:"missing"`
	Covered   []Item `json:"covered"`
}

// Analyze compares the profile against its goal.
//
// For every target skill the developer does not yet have, the skill is added as
// a target gap and any missing ancestor is added as a prerequisite gap. Manual
// additions and removals from the profile are applied last, so the user always
// has the final say.
func Analyze(g *graph.Graph, p profile.Profile) Result {
	res := Result{GoalTitle: p.Goal.Title}
	seen := map[int]bool{}

	addMissing := func(id int, kind, requiredBy string) {
		if seen[id] {
			return
		}
		skill, ok := g.Get(id)
		if !ok {
			return
		}
		seen[id] = true
		res.Missing = append(res.Missing, Item{
			SkillID:    id,
			Name:       skill.Name,
			Kind:       kind,
			RequiredBy: requiredBy,
			Current:    p.Level(id),
			Required:   1,
			Depth:      g.Depth(id),
		})
	}

	for _, id := range p.Goal.TargetSkills {
		// A manually removed target is dropped before we expand its
		// prerequisites, so removing React.js also removes the JavaScript
		// prerequisite that only existed because of it.
		if p.OverrideRemoved(id) {
			continue
		}
		if p.HasSkill(id) {
			if skill, ok := g.Get(id); ok {
				res.Covered = append(res.Covered, Item{
					SkillID: id, Name: skill.Name, Kind: KindTarget,
					Current: p.Level(id), Required: 1, Depth: g.Depth(id),
				})
			}
			continue
		}
		addMissing(id, KindTarget, "")

		// Pull in every missing ancestor as a prerequisite.
		for _, anc := range g.Ancestors(id) {
			if !p.HasSkill(anc.ID) {
				if target, ok := g.Get(id); ok {
					addMissing(anc.ID, KindPrerequisite, target.Name)
				}
			}
		}
	}

	// Manual additions.
	for _, id := range p.GapOverrides.Added {
		if p.HasSkill(id) || seen[id] {
			continue
		}
		skill, ok := g.Get(id)
		if !ok {
			continue
		}
		seen[id] = true
		res.Missing = append(res.Missing, Item{
			SkillID: id, Name: skill.Name, Kind: KindManual,
			Manual: true, Required: 1, Depth: g.Depth(id),
		})
	}

	// Manual removals.
	if len(p.GapOverrides.Removed) > 0 {
		kept := res.Missing[:0]
		for _, it := range res.Missing {
			if p.OverrideRemoved(it.SkillID) {
				continue
			}
			kept = append(kept, it)
		}
		res.Missing = kept
	}

	// Learning order: shallower (more foundational) skills first.
	sort.SliceStable(res.Missing, func(i, j int) bool {
		if res.Missing[i].Depth != res.Missing[j].Depth {
			return res.Missing[i].Depth < res.Missing[j].Depth
		}
		return res.Missing[i].Name < res.Missing[j].Name
	})
	sort.SliceStable(res.Covered, func(i, j int) bool {
		return res.Covered[i].Name < res.Covered[j].Name
	})
	return res
}
