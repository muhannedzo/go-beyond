# Work log

## About your build

| | |
|---|---|
| Stack you built in | Go (standard library only, `net/http`, `//go:embed`) |
| Interface (API, CLI, UI, other) | HTTP API + embedded single-page web UI (HTML/CSS/JS) |
| Coding agent(s) and model(s) | TRAE Agent |
| LLM used in the agent feature | OpenAI-compatible chat completions API (`LLM_API_KEY`), with local rule/graph fallback |
| Extensions built, if any | Stack-to-stack mental model translator, readiness checkpoints, dependency file skill import, time-to-goal estimator, Markdown export, simulated LLM failure toggle |

## Decisions

### D1. Standard-library Go HTTP service with embedded SPA and atomic JSON persistence

- **When:** day 1
- **Area:** architecture
- **Context:** Needed a self-contained service exposing all five core capabilities with a clean UI and reliable persistence without heavy external setup.
- **Options considered:** External database (PostgreSQL/SQLite) with third-party router/framework; stdlib `net/http` with `//go:embed` UI and atomic JSON file persistence (`data/profile.json`).
- **Choice:** Stdlib `net/http`, embedded single-page UI, and atomic JSON persistence.
- **Why:** Zero external dependencies, single-binary build, and easy local demo setup. Trade-off: less suited for high-concurrency multi-user writes than a relational database.
- **Agent's role:** Scaffolded the Go packages (`graph`, `profile`, `gap`, `path`, `agent`, `api`), embedded `web/` UI, and atomic JSON store; I reviewed behavior and extended profile fields (level and years).
- **Commits:** `<hash>`
- **Looking back:** Same choice for a focused hackathon build; with more time, I would add optional SQLite support for multi-profile histories.

### D2. Forest prerequisite traversal over `skills.json`

- **When:** day 1
- **Area:** data
- **Context:** `skills.json` is structured as a forest (`id`, `name`, `parent_id`) rather than a flat skill list or explicit goal mapping.
- **Options considered:** Flat skill matching only; ancestor traversal treating missing parent skills as prerequisites alongside goal templates and manual overrides.
- **Choice:** Forest ancestor traversal for prerequisites, ordered learning paths, and dynamic recalculation on edits.
- **Why:** Surfaces foundational prerequisites automatically and adapts cleanly when skills or goals change. Trade-off: relies on seeded goal templates for default targets.
- **Agent's role:** Implemented graph parsing, prerequisite resolution, depth ordering, and unit tests; I verified edge cases during live testing and manual gap edits.
- **Commits:** `<hash>`
- **Looking back:** Same core approach; I would make goal templates configurable from an external file as well.

### D3. Resilient LLM agent with graph/rule-based fallback and failure simulation toggle

- **When:** day 1–2
- **Area:** agent setup
- **Context:** Learning path enrichment and mental model translation must work reliably even without an API key, during network/LLM failures, or during live demos.
- **Options considered:** Fail fast when `LLM_API_KEY` is missing or requests fail; always invoke an external LLM; use `LLM_API_KEY` when available with deterministic graph/rule-based fallback plus a demo failure toggle.
- **Choice:** Live LLM integration when configured, automatic local fallback on missing key or error, and a `simulate_failure` toggle.
- **Why:** Guarantees uninterrupted functionality and clear status visibility in both real failures and demos. Trade-off: fallback responses are structured/rule-based rather than generative.
- **Agent's role:** Built the LLM client, local fallback logic, `simulate_failure` flag, and status badge/banner in the UI; I tested fallback behavior during demo runs.
- **Commits:** `<hash>`
- **Looking back:** Same choice; I would add configurable model presets and response caching.

### D4. Learning extensions: readiness checkpoints, mental model translation, dependency import, time estimator, and Markdown export

- **When:** day 2
- **Area:** interface
- **Context:** Wanted stronger learning feedback, faster profile setup, and portable roadmaps beyond the baseline five capabilities.
- **Options considered:** Keep only the five core features; add targeted extensions integrated directly into the existing workflow.
- **Choice:** Added readiness quizzes before step completion, stack-to-stack concept mapping, dependency file skill extraction, time-to-goal estimation, and `.md` export.
- **Why:** Makes progress checks active, speeds up demo/real onboarding, and lets users save their roadmap. Trade-off: slightly denser UI and more state to keep in sync.
- **Agent's role:** Implemented the endpoints, client-side UI flows, and tests; I verified each extension end-to-end and refined the demo flow.
- **Commits:** `<hash>`
- **Looking back:** Same choice; I would expand parser coverage for additional lock/manifest formats.

## Anything else

- Local JSON storage is designed for single-user local usage rather than concurrent multi-user workloads.
- Run `git log --grep="Decision: D1" --oneline` and `git log --oneline -- .worklog/README.md` before final submission to verify commit traceability.