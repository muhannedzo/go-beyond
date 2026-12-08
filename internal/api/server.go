// Package api exposes the HTTP JSON API and serves the single-page UI.
package api

import (
	"io/fs"
	"log"
	"net/http"
	"time"

	"go-beyond/internal/agent"
	"go-beyond/internal/graph"
	"go-beyond/internal/profile"
)

// Server holds the dependencies shared by all handlers.
type Server struct {
	graph *graph.Graph
	store *profile.Store
	agent *agent.Service
	webFS fs.FS
}

// New wires the API routes and the static UI into a single http.Handler.
func New(g *graph.Graph, store *profile.Store, ag *agent.Service, webFS fs.FS) http.Handler {
	s := &Server{graph: g, store: store, agent: ag, webFS: webFS}
	return withLogging(s.routes())
}

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", s.handleHealth)
	mux.HandleFunc("GET /api/skills", s.handleSkills)
	mux.HandleFunc("GET /api/goals", s.handleGoals)

	mux.HandleFunc("GET /api/state", s.handleState)
	mux.HandleFunc("GET /api/profile", s.handleGetProfile)
	mux.HandleFunc("PUT /api/profile", s.handlePutProfile)
	mux.HandleFunc("GET /api/gap", s.handleGap)
	mux.HandleFunc("GET /api/path", s.handlePath)
	mux.HandleFunc("GET /api/path/markdown", s.handlePathMarkdown)

	mux.HandleFunc("POST /api/gap/add", s.handleGapAdd)
	mux.HandleFunc("POST /api/gap/remove", s.handleGapRemove)
	mux.HandleFunc("POST /api/path/complete", s.handleComplete)
	mux.HandleFunc("POST /api/agent/enrich", s.handleEnrich)

	// Extensions.
	mux.HandleFunc("POST /api/agent/translate", s.handleTranslate)
	mux.HandleFunc("GET /api/quiz", s.handleQuiz)
	mux.HandleFunc("POST /api/quiz/check", s.handleQuizCheck)
	mux.HandleFunc("POST /api/profile/import", s.handleImport)

	if s.webFS != nil {
		mux.Handle("GET /", http.FileServerFS(s.webFS))
	}
	return mux
}

// withLogging records method, path, status and duration for every request.
func withLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		log.Printf("%s %s -> %d (%s)", r.Method, r.URL.Path, rec.status, time.Since(start).Round(time.Millisecond))
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}
