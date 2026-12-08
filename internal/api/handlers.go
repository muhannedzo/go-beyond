package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"go-beyond/internal/agent"
	"go-beyond/internal/gap"
	"go-beyond/internal/path"
	"go-beyond/internal/profile"
)

// --- read endpoints ---------------------------------------------------------

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status":     "ok",
		"agent_mode": s.agent.Mode(),
		"skills":     s.graph.Size(),
	})
}

func (s *Server) handleSkills(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"skills": s.graph.All()})
}

func (s *Server) handleGoals(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"goals": goalTemplates()})
}

// state bundles the derived data the UI needs after any change, so the client
// never has to fan out several requests or worry about ordering.
func (s *Server) state() map[string]any {
	p := s.store.Get()
	return map[string]any{
		"profile": p,
		"gap":     gap.Analyze(s.graph, p),
		"path":    path.Generate(s.graph, p),
	}
}

func (s *Server) handleState(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.state())
}

func (s *Server) handleGetProfile(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.store.Get())
}

func (s *Server) handleGap(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, gap.Analyze(s.graph, s.store.Get()))
}

func (s *Server) handlePath(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, path.Generate(s.graph, s.store.Get()))
}

// handlePathMarkdown streams the current learning path as a downloadable file.
func (s *Server) handlePathMarkdown(w http.ResponseWriter, r *http.Request) {
	md := path.Markdown(s.graph, s.store.Get())
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="learning-path.md"`)
	_, _ = w.Write([]byte(md))
}

// --- write endpoints --------------------------------------------------------

func (s *Server) handlePutProfile(w http.ResponseWriter, r *http.Request) {
	var p profile.Profile
	if err := decodeJSON(w, r, &p); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	s.normalize(&p)
	if _, err := s.store.Save(p); err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, s.state())
}

func (s *Server) handleGapAdd(w http.ResponseWriter, r *http.Request) {
	id, ok := s.readSkillID(w, r)
	if !ok {
		return
	}
	if _, err := s.store.Update(func(p *profile.Profile) {
		p.GapOverrides.Removed = removeInt(p.GapOverrides.Removed, id)
		if !containsInt(p.GapOverrides.Added, id) {
			p.GapOverrides.Added = append(p.GapOverrides.Added, id)
		}
	}); err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, s.state())
}

func (s *Server) handleGapRemove(w http.ResponseWriter, r *http.Request) {
	id, ok := s.readSkillID(w, r)
	if !ok {
		return
	}
	if _, err := s.store.Update(func(p *profile.Profile) {
		p.GapOverrides.Added = removeInt(p.GapOverrides.Added, id)
		if !containsInt(p.GapOverrides.Removed, id) {
			p.GapOverrides.Removed = append(p.GapOverrides.Removed, id)
		}
	}); err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, s.state())
}

type completeRequest struct {
	SkillID int  `json:"skill_id"`
	Done    bool `json:"done"`
}

func (s *Server) handleComplete(w http.ResponseWriter, r *http.Request) {
	var req completeRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	if _, ok := s.graph.Get(req.SkillID); !ok {
		writeErr(w, http.StatusBadRequest, errors.New("unknown skill_id"))
		return
	}
	if _, err := s.store.Update(func(p *profile.Profile) {
		if req.Done {
			if !containsInt(p.Completed, req.SkillID) {
				p.Completed = append(p.Completed, req.SkillID)
			}
			return
		}
		p.Completed = removeInt(p.Completed, req.SkillID)
	}); err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, s.state())
}

// handleEnrich runs the agent feature. It always returns usable advice: the
// LLM result when available, otherwise a local fallback with an explanation.
func (s *Server) handleEnrich(w http.ResponseWriter, r *http.Request) {
	var req struct {
		SimulateFailure bool `json:"simulate_failure"`
	}
	// The body is optional; an empty body simply means "no simulation".
	_ = decodeJSON(w, r, &req)

	p := s.store.Get()
	analyzed := gap.Analyze(s.graph, p)

	in := agent.Input{GoalTitle: p.Goal.Title}
	for _, sl := range p.Skills {
		if skill, ok := s.graph.Get(sl.SkillID); ok {
			in.Known = append(in.Known, agent.SkillRef{ID: skill.ID, Name: skill.Name})
		}
	}
	for _, item := range analyzed.Missing {
		in.Missing = append(in.Missing, agent.SkillRef{ID: item.SkillID, Name: item.Name, Kind: item.Kind})
	}

	writeJSON(w, http.StatusOK, s.agent.Enrich(r.Context(), in, agent.Options{SimulateFailure: req.SimulateFailure}))
}

// --- helpers ----------------------------------------------------------------

func (s *Server) readSkillID(w http.ResponseWriter, r *http.Request) (int, bool) {
	var req struct {
		SkillID int `json:"skill_id"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return 0, false
	}
	if _, ok := s.graph.Get(req.SkillID); !ok {
		writeErr(w, http.StatusBadRequest, errors.New("unknown skill_id"))
		return 0, false
	}
	return req.SkillID, true
}

// normalize drops unknown IDs, clamps levels and removes duplicates so stored
// state stays consistent with the skill graph no matter what the client sends.
func (s *Server) normalize(p *profile.Profile) {
	seen := map[int]bool{}
	skills := make([]profile.SkillLevel, 0, len(p.Skills))
	for _, sl := range p.Skills {
		if _, ok := s.graph.Get(sl.SkillID); !ok || seen[sl.SkillID] {
			continue
		}
		seen[sl.SkillID] = true
		sl.Level = clamp(sl.Level, 1, 5)
		if sl.Years < 0 {
			sl.Years = 0
		}
		skills = append(skills, sl)
	}
	p.Skills = skills

	targets := make([]int, 0, len(p.Goal.TargetSkills))
	tseen := map[int]bool{}
	for _, id := range p.Goal.TargetSkills {
		if _, ok := s.graph.Get(id); !ok || tseen[id] {
			continue
		}
		tseen[id] = true
		targets = append(targets, id)
	}
	p.Goal.TargetSkills = targets

	p.GapOverrides.Added = s.validUnique(p.GapOverrides.Added)
	p.GapOverrides.Removed = s.validUnique(p.GapOverrides.Removed)
	p.Completed = s.validUnique(p.Completed)
	if p.Goal.Type == "" {
		p.Goal.Type = "role"
	}
}

func (s *Server) validUnique(ids []int) []int {
	out := make([]int, 0, len(ids))
	seen := map[int]bool{}
	for _, id := range ids {
		if _, ok := s.graph.Get(id); !ok || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func containsInt(xs []int, v int) bool {
	for _, x := range xs {
		if x == v {
			return true
		}
	}
	return false
}

func removeInt(xs []int, v int) []int {
	out := xs[:0]
	for _, x := range xs {
		if x != v {
			out = append(out, x)
		}
	}
	return out
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if v != nil {
		_ = json.NewEncoder(w).Encode(v)
	}
}

func writeErr(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

func decodeJSON(w http.ResponseWriter, r *http.Request, v any) error {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	if err := dec.Decode(v); err != nil {
		return fmt.Errorf("invalid JSON body: %w", err)
	}
	return nil
}
