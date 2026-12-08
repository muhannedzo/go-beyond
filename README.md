# Go beyond your stack

**A learning-path service that turns a skill graph + a developer profile into a concrete plan to reach a new role, project or stack.**

Built for the Proxify *"Go beyond your stack"* challenge.

| | |
|---|---|
| **Stack** | Go (standard library only) — `net/http` with Go 1.22+ `ServeMux` routing |
| **Interface** | Single-page web UI served by the Go server + a JSON API |
| **Data** | `skills.json` (skill graph) + `data/profile.json` (your state, written atomically) |
| **Agent** | Any OpenAI-compatible LLM, with a graph-based local fallback |

Everything ships as one binary: the HTML/CSS/JS UI is embedded with `//go:embed`, and the
service has **zero third-party dependencies**.

---

## The five core capabilities

| # | Capability | Where it lives |
|---|---|---|
| 1 | **Skill profile** — skills with proficiency (Beginner / Intermediate / Advanced) and years of experience, plus a goal (role / project / stack) | [internal/profile](internal/profile) · `PUT /api/profile` |
| 2 | **Gap analysis** — missing target skills + missing prerequisites from the graph, with manual add/remove | [internal/gap](internal/gap) · `GET /api/gap`, `POST /api/gap/add|remove` |
| 3 | **Learning path** — ordered, step-by-step plan that maps known skills to new ones | [internal/path](internal/path) · `GET /api/path` |
| 4 | **Progress check** — a per-step **Complete** toggle gated by a short readiness checkpoint, a highlighted **Next Step** badge, and a visible banner whenever the path auto-recalculates | [internal/path](internal/path) · [internal/quiz](internal/quiz) · `POST /api/path/complete` |
| 5 | **Agent feature** — LLM-enriched advice with a resilient graph-based fallback, plus a **Simulate LLM failure** toggle for demos | [internal/agent](internal/agent) · `POST /api/agent/enrich` |

The skill graph in [skills.json](skills.json) is a forest: each skill optionally points at a
broader parent (e.g. `React.js → JavaScript`, `PostgreSQL → SQL`, `OpenAI API → AI`). That
hierarchy is what powers prerequisite detection, learning-path ordering, and the offline
"fallback" intelligence.

### Extensions (beyond the rubric)

Five extras are included on top of the five core capabilities:

| Extension | What it does | Where it lives |
|---|---|---|
| **Stack-to-stack mental model translator** | Explains how the concepts you already know map onto the target stack — e.g. Laravel *Eloquent* → Go *structs*, *Controllers* → `net/http` *handlers*, *Services* → *packages*. Uses the LLM when available and a curated rule-based concept map otherwise. A **Simulate LLM failure** toggle demos the fallback. | [internal/agent/concepts.go](internal/agent/concepts.go), [internal/agent/translate.go](internal/agent/translate.go) · `POST /api/agent/translate` |
| **Interactive readiness quiz / checkpoint** | Marking a path step **done** opens a one-question multiple-choice checkpoint on that step's topic, with instant pass/fail feedback. Curated questions cover common skills; the rest are generated from the skill graph. The answer key is recomputed server-side and never trusted from the client. | [internal/quiz](internal/quiz) · `GET /api/quiz`, `POST /api/quiz/check` |
| **Auto-detect skills from dependency files** | Paste or upload `package.json`, `composer.json`, `go.mod` or `requirements.txt` and the backend parses the dependencies into skills, pre-populating Section 1. | [internal/detect](internal/detect) · `POST /api/profile/import` |
| **Estimated time to goal** | Estimates the remaining hours and weeks from the open gap, scaled by your average experience level and how close the target stack is to what you already know. Shown as a chip above the learning path. | [internal/path/estimate.go](internal/path/estimate.go) · `estimated_hours`/`estimated_weeks` on `GET /api/path` |
| **Export learning path as Markdown** | Downloads the whole roadmap — next step, progress, estimate, a `- [ ]`/`- [x]` checklist, and the skills you already have — as a `.md` file. | [internal/path/markdown.go](internal/path/markdown.go) · `GET /api/path/markdown` |

---

## Requirements

- **Go** — the version pinned in [go.mod](go.mod). No other tools or packages are needed.

## Run it locally

```bash
# from the repository root
go run .
```

Then open **http://localhost:8080** in your browser.

To build a standalone binary instead:

```bash
go build -o go-beyond .
./go-beyond          # Windows: .\go-beyond.exe
```

### Configuration

Copy the example environment file and edit it:

```bash
cp .env.example .env        # Windows: copy .env.example .env
```

| Variable | Default | Purpose |
|---|---|---|
| `LLM_API_KEY` | *(empty)* | API key for the LLM. **Empty = fallback mode.** Never commit this. |
| `LLM_BASE_URL` | `https://api.openai.com/v1` | Any OpenAI-compatible endpoint (see below). |
| `LLM_MODEL` | `gpt-4o-mini` | Model used for enrichment. |
| `ADDR` | `:8080` | Listen address. |
| `SKILLS_FILE` | `skills.json` | Path to the skill graph. |
| `PROFILE_FILE` | `data/profile.json` | Where your profile is persisted. |

`.env` is gitignored; `.env.example` is committed. **No secret ever lives in the code.**

---

## Testing the agent — both modes

### Fallback mode (no key needed)

Leave `LLM_API_KEY` empty (the default) and start the service. The agent feature still works:
it produces advice locally from the skill graph, and the UI badge shows `agent: fallback`.

1. `go run .`
2. Pick a goal template (e.g. *Frontend Developer (React)*) and add a couple of skills you know.
3. Click **Enrich learning path** → you get advice for every step, and the reason line reads
   *"No LLM_API_KEY configured - using local graph-based advice."*

This path is also what you get automatically if the LLM **times out, errors, or returns
unusable output** — the feature never breaks.

### Forcing the fallback on demand (demo)

Even with a key configured, tick **Simulate LLM failure** in Section 6 (Agent enrichment) — or
Section 5 (Stack-to-stack translator) — before clicking its action button. The request sends
`{ "simulate_failure": true }`, the agent short-circuits the LLM call, and the UI shows the
`agent: fallback` badge with the reason
*"Simulated LLM failure (demo toggle) - using local graph-based advice."* This is the quickest way
to show graceful degradation in a short demo without touching your `.env`.

### AI mode (real LLM)

Set a key and restart. The badge switches to `agent: LLM`.

```bash
# .env
LLM_API_KEY=sk-...your-key...
```

**OpenAI**
```env
LLM_BASE_URL=https://api.openai.com/v1
LLM_MODEL=gpt-4o-mini
```

**Google Gemini** (OpenAI-compatible endpoint)
```env
LLM_BASE_URL=https://generativelanguage.googleapis.com/v1beta/openai
LLM_MODEL=gemini-1.5-flash
```

**OpenRouter / a local server** — point `LLM_BASE_URL` at any `/v1`-style endpoint.

You can flip between the two modes at any time by adding or removing the key, which is the
easiest way to demo ai-mode vs. fallback-mode on screen.

---

## API reference

| Method | Path | Description |
|---|---|---|
| GET | `/api/health` | Status, current agent mode, skill count |
| GET | `/api/skills` | The full skill graph |
| GET | `/api/goals` | Built-in goal templates |
| GET | `/api/state` | Profile + gap + path in one payload |
| GET | `/api/profile` | The stored profile |
| PUT | `/api/profile` | Replace the profile (validated against the graph) |
| GET | `/api/gap` | Current gap analysis |
| GET | `/api/path` | Current learning path (includes `estimated_hours` / `estimated_weeks`) |
| GET | `/api/path/markdown` | Download the learning path as a Markdown file (`text/markdown`, attachment) |
| POST | `/api/gap/add` | `{ "skill_id": 52 }` — add a skill to the gap by hand |
| POST | `/api/gap/remove` | `{ "skill_id": 22 }` — remove a skill from the gap |
| POST | `/api/path/complete` | `{ "skill_id": 221, "done": true }` — set step progress |
| POST | `/api/agent/enrich` | Enrich the path; optional body `{ "simulate_failure": true }` forces the fallback; returns `mode` (`llm`/`fallback`) + `reason` |
| POST | `/api/agent/translate` | Map your current stack onto the target stack; optional body `{ "simulate_failure": true }` forces the rule-based mapping; returns `mode` + `concepts` |
| GET | `/api/quiz?skill_id=52` | Readiness checkpoint question for a skill (no answer key) |
| POST | `/api/quiz/check` | `{ "skill_id": 52, "answer": 0 }` — grade the answer; returns `{ correct, correct_index, explanation }` |
| POST | `/api/profile/import` | `{ "content": "...", "filename": "package.json" }` — detect skills from a dependency file and pre-populate the profile |

All write endpoints return the fresh `{ profile, gap, path }` state so the UI stays in sync.
`/api/profile/import` additionally returns an `import` summary (`source`, `detected`, `added`).

---

## Project layout

```
main.go                     # wiring, .env loading, embedded UI, server
internal/graph/             # skill-graph parsing + traversal (+ tests)
internal/profile/           # profile model + atomic JSON store
internal/gap/               # gap analysis with manual overrides
internal/path/              # learning-path generation + progress, time estimate, Markdown export
internal/agent/             # LLM client + rule-based fallback (enrich + stack-to-stack translator)
internal/quiz/              # readiness-checkpoint questions (curated + graph-derived) (+ tests)
internal/detect/            # dependency-file parsing (package.json, composer.json, go.mod, requirements.txt) (+ tests)
internal/api/               # router, handlers, goal templates
web/                        # single-page UI (index.html, styles.css, app.js)
skills.json                 # the skill graph
```

Run the tests:

```bash
go test ./...
```

---

## Notes on safety and data

- Secrets live only in `.env` (gitignored). The app never logs them.
- Profile writes are atomic (temp file + rename), so a crash can't corrupt your data.
- Input is validated against the skill graph, so unknown skills or out-of-range levels are
  dropped instead of stored.
