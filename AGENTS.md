# AGENTS.md

## Project Overview
This repository implements a Go web service and embedded single-page UI for skill gap analysis, personalized learning paths, progress tracking, and resilient AI/fallback enrichment.

## Engineering Conventions
- Keep the Go backend idiomatic and reliant on the standard library (`net/http`, `//go:embed`) unless a dependency is explicitly needed.
- Persist user state cleanly to local JSON (`data/profile.json`) without committing runtime data or secrets.
- Never hardcode API keys or secrets; use environment variables such as `LLM_API_KEY` and keep `.env` ignored in Git.
- Ensure the agent feature gracefully falls back to local graph/rule-based logic when no key is set, requests fail, or failure simulation is enabled.
- Run `go build ./...`, `go vet ./...`, and `go test ./...` after code changes.

## Privacy & Submission Hygiene
- Do not include personal names, emails, credentials, or machine-specific local paths (such as `C:\Users\...`) in tracked files or logs.