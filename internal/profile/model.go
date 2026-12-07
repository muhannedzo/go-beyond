// Package profile holds the developer's persisted state: current skills,
// their goal, any manual edits to the computed gap, and progress on the path.
package profile

// SkillLevel is one entry in a developer's skill profile.
type SkillLevel struct {
	SkillID int     `json:"skill_id"`
	Level   int     `json:"level"` // 1 (awareness) .. 5 (expert)
	Years   float64 `json:"years"`
}

// Goal is the target the developer is working towards: a role, a project or
// a new stack. TargetSkills lists the skill IDs the goal requires.
type Goal struct {
	Title        string `json:"title"`
	Type         string `json:"type"` // role | project | stack
	TargetSkills []int  `json:"target_skills"`
	Notes        string `json:"notes"`
}

// Overrides captures manual edits to the computed gap list.
type Overrides struct {
	Added   []int `json:"added"`
	Removed []int `json:"removed"`
}

// Profile is the persisted state of a single developer.
type Profile struct {
	Name         string       `json:"name"`
	Skills       []SkillLevel `json:"skills"`
	Goal         Goal         `json:"goal"`
	GapOverrides Overrides    `json:"gap_overrides"`
	Completed    []int        `json:"completed"`
}

// Level returns the proficiency level for a skill (0 means "does not have it").
func (p Profile) Level(skillID int) int {
	for _, s := range p.Skills {
		if s.SkillID == skillID {
			return s.Level
		}
	}
	return 0
}

// HasSkill reports whether the developer has any proficiency in a skill.
func (p Profile) HasSkill(skillID int) bool { return p.Level(skillID) > 0 }

// IsCompleted reports whether a learning-path step has been marked done.
func (p Profile) IsCompleted(skillID int) bool { return containsInt(p.Completed, skillID) }

// OverrideAdded reports whether a skill was manually added to the gap list.
func (p Profile) OverrideAdded(skillID int) bool { return containsInt(p.GapOverrides.Added, skillID) }

// OverrideRemoved reports whether a skill was manually removed from the gap list.
func (p Profile) OverrideRemoved(skillID int) bool {
	return containsInt(p.GapOverrides.Removed, skillID)
}

func containsInt(xs []int, v int) bool {
	for _, x := range xs {
		if x == v {
			return true
		}
	}
	return false
}
