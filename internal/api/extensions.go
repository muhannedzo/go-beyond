package api

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"go-beyond/internal/agent"
	"go-beyond/internal/detect"
	"go-beyond/internal/gap"
	"go-beyond/internal/profile"
	"go-beyond/internal/quiz"
)

// --- Stack-to-stack mental model translator ---------------------------------

// handleTranslate runs the mental-model translator. Like the enrich agent it
// always returns a usable mapping: the LLM result when available, otherwise a
// local rule-based translation with an explanation.
func (s *Server) handleTranslate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		SimulateFailure bool `json:"simulate_failure"`
	}
	// The body is optional; an empty body simply means "no simulation".
	_ = decodeJSON(w, r, &req)

	p := s.store.Get()
	in := agent.TranslateInput{GoalTitle: p.Goal.Title}
	for _, sl := range p.Skills {
		if skill, ok := s.graph.Get(sl.SkillID); ok {
			in.Known = append(in.Known, agent.SkillRef{ID: skill.ID, Name: skill.Name})
		}
	}
	for _, item := range gap.Analyze(s.graph, p).Missing {
		in.Missing = append(in.Missing, agent.SkillRef{ID: item.SkillID, Name: item.Name, Kind: item.Kind})
	}

	writeJSON(w, http.StatusOK, s.agent.Translate(r.Context(), in, agent.Options{SimulateFailure: req.SimulateFailure}))
}

// --- Interactive readiness quiz / checkpoint --------------------------------

// checkpoint builds the deterministic readiness question for a skill, enriched
// with graph context so generated questions offer plausible alternatives.
func (s *Server) checkpoint(skillID int) (quiz.Checkpoint, bool) {
	skill, ok := s.graph.Get(skillID)
	if !ok {
		return quiz.Checkpoint{}, false
	}
	ref := quiz.Ref{SkillID: skill.ID, Name: skill.Name}
	if parent, ok := s.graph.Parent(skill.ID); ok {
		ref.Parent = parent.Name
	}
	for _, c := range s.graph.Children(skill.ID) {
		ref.Children = append(ref.Children, c.Name)
	}
	// Sibling skills make good, relevant wrong answers.
	if skill.ParentID != nil {
		for _, sib := range s.graph.Children(*skill.ParentID) {
			if sib.ID != skill.ID {
				ref.Distractors = append(ref.Distractors, sib.Name)
			}
		}
	}
	return quiz.Generate(ref), true
}

// handleQuiz returns the (answer-free) checkpoint question for a skill.
func (s *Server) handleQuiz(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(strings.TrimSpace(r.URL.Query().Get("skill_id")))
	if err != nil {
		writeErr(w, http.StatusBadRequest, errors.New("skill_id query parameter is required"))
		return
	}
	cp, ok := s.checkpoint(id)
	if !ok {
		writeErr(w, http.StatusBadRequest, errors.New("unknown skill_id"))
		return
	}
	writeJSON(w, http.StatusOK, cp.Public())
}

// handleQuizCheck grades a checkpoint answer and returns instant feedback. The
// answer key is recomputed server-side, never trusted from the client.
func (s *Server) handleQuizCheck(w http.ResponseWriter, r *http.Request) {
	var req struct {
		SkillID int `json:"skill_id"`
		Answer  int `json:"answer"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	cp, ok := s.checkpoint(req.SkillID)
	if !ok {
		writeErr(w, http.StatusBadRequest, errors.New("unknown skill_id"))
		return
	}
	writeJSON(w, http.StatusOK, cp.Check(req.Answer))
}

// --- Auto-detect skills from dependency files -------------------------------

// handleImport parses a pasted dependency manifest, maps its dependencies onto
// graph skills and pre-populates the profile, then returns the fresh state plus
// a summary of what was detected and added.
func (s *Server) handleImport(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Content  string `json:"content"`
		Filename string `json:"filename"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	if strings.TrimSpace(req.Content) == "" {
		writeErr(w, http.StatusBadRequest, errors.New("content is required"))
		return
	}

	res, err := detect.Detect(req.Content, req.Filename)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}

	type addedSkill struct {
		SkillID int    `json:"skill_id"`
		Name    string `json:"name"`
	}
	added := make([]addedSkill, 0, len(res.Skills))
	if _, err := s.store.Update(func(p *profile.Profile) {
		for _, name := range res.Skills {
			skill, ok := s.graph.ByName(name)
			if !ok || p.HasSkill(skill.ID) {
				continue
			}
			p.Skills = append(p.Skills, profile.SkillLevel{SkillID: skill.ID, Level: 2})
			added = append(added, addedSkill{SkillID: skill.ID, Name: skill.Name})
		}
	}); err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}

	state := s.state()
	state["import"] = map[string]any{
		"source":   res.Source,
		"detected": res.Skills,
		"added":    added,
	}
	writeJSON(w, http.StatusOK, state)
}
