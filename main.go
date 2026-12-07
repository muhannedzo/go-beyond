// Command go-beyond runs the "Go beyond your stack" learning-path service.
//
// It loads the skill graph and the user's profile, then serves a JSON API and
// a single-page UI from one binary. Configuration comes from environment
// variables (loaded from an optional .env file); secrets are never hardcoded.
package main

import (
	"bufio"
	"embed"
	"errors"
	"io/fs"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"go-beyond/internal/agent"
	"go-beyond/internal/api"
	"go-beyond/internal/graph"
	"go-beyond/internal/profile"
)

//go:embed all:web
var embeddedWeb embed.FS

func main() {
	loadDotEnv(".env")

	addr := envOr("ADDR", ":8080")
	skillsPath := envOr("SKILLS_FILE", "skills.json")
	profilePath := envOr("PROFILE_FILE", "data/profile.json")

	g, err := graph.Load(skillsPath)
	if err != nil {
		log.Fatalf("load skill graph: %v", err)
	}

	store, err := profile.NewStore(profilePath)
	if err != nil {
		log.Fatalf("load profile: %v", err)
	}

	webFS, err := fs.Sub(embeddedWeb, "web")
	if err != nil {
		log.Fatalf("prepare embedded UI: %v", err)
	}

	agentSvc := agent.NewService()

	srv := &http.Server{
		Addr:              addr,
		Handler:           api.New(g, store, agentSvc, webFS),
		ReadHeaderTimeout: 15 * time.Second,
	}

	log.Printf("go-beyond listening on http://localhost%s (skills: %d, agent mode: %s)",
		addr, g.Size(), agentSvc.Mode())
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("server error: %v", err)
	}
}

// loadDotEnv sets variables from a .env file when present. Real environment
// variables always win, and nothing read here is ever logged.
func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.Trim(strings.TrimSpace(val), `"'`)
		if _, exists := os.LookupEnv(key); !exists {
			_ = os.Setenv(key, val)
		}
	}
}

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}
