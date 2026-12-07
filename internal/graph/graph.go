// Package graph loads and traverses the Proxify skill taxonomy (skills.json).
//
// The taxonomy is a forest: every skill optionally points at a parent skill
// that represents a broader concept (for example React.js -> JavaScript).
// That hierarchy is what lets us reason about prerequisites and about which
// new skills are "close" to the ones a developer already knows.
package graph

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
)

// Skill is a single node in the skill taxonomy.
type Skill struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	ParentID *int   `json:"parent_id"`
}

// Graph is an indexed, read-only view over the skill taxonomy.
// Once built it is never mutated, so it is safe for concurrent reads.
type Graph struct {
	skills   map[int]Skill
	children map[int][]int
	roots    []int
	byName   map[string]int
}

// Load reads skills.json from disk and builds a Graph.
func Load(path string) (*Graph, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read skill graph %q: %w", path, err)
	}
	return Parse(data)
}

// Parse builds a Graph from raw skills.json content.
func Parse(data []byte) (*Graph, error) {
	var skills []Skill
	if err := json.Unmarshal(data, &skills); err != nil {
		return nil, fmt.Errorf("parse skill graph: %w", err)
	}

	g := &Graph{
		skills:   make(map[int]Skill, len(skills)),
		children: make(map[int][]int),
		byName:   make(map[string]int, len(skills)),
	}
	for _, s := range skills {
		g.skills[s.ID] = s
		g.byName[strings.ToLower(strings.TrimSpace(s.Name))] = s.ID
	}
	for _, s := range skills {
		if s.ParentID == nil || !g.hasSkill(*s.ParentID) {
			// Roots and orphans (whose parent is missing) anchor their own
			// tree so that every node stays reachable during traversal.
			g.roots = append(g.roots, s.ID)
			continue
		}
		g.children[*s.ParentID] = append(g.children[*s.ParentID], s.ID)
	}

	sort.Ints(g.roots)
	for _, ids := range g.children {
		sort.Ints(ids)
	}
	return g, nil
}

// Size returns the number of skills in the graph.
func (g *Graph) Size() int { return len(g.skills) }

// Get returns the skill with the given ID.
func (g *Graph) Get(id int) (Skill, bool) {
	s, ok := g.skills[id]
	return s, ok
}

// ByName finds a skill by name, case-insensitively.
func (g *Graph) ByName(name string) (Skill, bool) {
	id, ok := g.byName[strings.ToLower(strings.TrimSpace(name))]
	if !ok {
		return Skill{}, false
	}
	return g.skills[id], true
}

// All returns every skill, sorted by name then ID.
func (g *Graph) All() []Skill {
	out := make([]Skill, 0, len(g.skills))
	for _, s := range g.skills {
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Name == out[j].Name {
			return out[i].ID < out[j].ID
		}
		return out[i].Name < out[j].Name
	})
	return out
}

// Roots returns the top-level skills (those without a parent).
func (g *Graph) Roots() []Skill { return g.byIDs(g.roots) }

// Children returns the direct children of a skill, sorted by name.
func (g *Graph) Children(id int) []Skill { return g.byIDs(g.children[id]) }

// Parent returns the parent of a skill, if any.
func (g *Graph) Parent(id int) (Skill, bool) {
	s, ok := g.skills[id]
	if !ok || s.ParentID == nil || !g.hasSkill(*s.ParentID) {
		return Skill{}, false
	}
	return g.skills[*s.ParentID], true
}

// Ancestors returns the chain of parents from the root down to the direct
// parent of id (broadest concept first). The skill itself is excluded.
func (g *Graph) Ancestors(id int) []Skill {
	var chain []Skill
	seen := map[int]bool{id: true}

	cur, ok := g.skills[id]
	for ok && cur.ParentID != nil {
		parent, exists := g.skills[*cur.ParentID]
		if !exists || seen[parent.ID] {
			break
		}
		chain = append(chain, parent)
		seen[parent.ID] = true
		cur = parent
	}

	// chain is nearest-parent-first; reverse it to root-first order.
	for i, j := 0, len(chain)-1; i < j; i, j = i+1, j-1 {
		chain[i], chain[j] = chain[j], chain[i]
	}
	return chain
}

// Depth returns how deep a skill sits in the taxonomy (roots are depth 0).
func (g *Graph) Depth(id int) int { return len(g.Ancestors(id)) }

// Search returns skills whose name contains the query, sorted by name.
func (g *Graph) Search(query string) []Skill {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return g.All()
	}
	var out []Skill
	for _, s := range g.All() {
		if strings.Contains(strings.ToLower(s.Name), query) {
			out = append(out, s)
		}
	}
	return out
}

func (g *Graph) hasSkill(id int) bool {
	_, ok := g.skills[id]
	return ok
}

func (g *Graph) byIDs(ids []int) []Skill {
	out := make([]Skill, 0, len(ids))
	for _, id := range ids {
		if s, ok := g.skills[id]; ok {
			out = append(out, s)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}
