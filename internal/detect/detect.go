// Package detect parses the text of a dependency manifest (package.json,
// composer.json, go.mod or requirements.txt) and maps its dependencies onto
// skill names from the skill graph, so a developer's existing skills can be
// pre-populated automatically instead of typed by hand.
package detect

import (
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"sort"
	"strings"
)

// Result is the outcome of scanning one dependency manifest.
type Result struct {
	Source string   `json:"source"` // detected file kind, e.g. "package.json"
	Skills []string `json:"skills"` // canonical skill names, deduped and ordered
}

// Detect inspects content (and an optional filename hint) and returns the
// skills implied by its dependencies. It returns an error only when the file
// cannot be recognised or parsed; an empty skill list is a valid result.
func Detect(content, filename string) (Result, error) {
	kind := detectKind(content, filename)
	switch kind {
	case "go.mod":
		return detectGoMod(content)
	case "package.json":
		return detectNpm(content)
	case "composer.json":
		return detectComposer(content)
	case "requirements.txt":
		return detectPip(content)
	default:
		return Result{}, errors.New("unrecognised dependency file (expected go.mod, package.json, composer.json or requirements.txt)")
	}
}

// detectKind chooses a parser from the filename, falling back to sniffing.
func detectKind(content, filename string) string {
	base := strings.ToLower(path.Base(strings.TrimSpace(filename)))
	switch base {
	case "go.mod":
		return "go.mod"
	case "package.json":
		return "package.json"
	case "composer.json":
		return "composer.json"
	case "requirements.txt", "requirements-dev.txt", "pipfile":
		return "requirements.txt"
	}

	trimmed := strings.TrimSpace(content)
	if strings.HasPrefix(trimmed, "module ") || strings.Contains(trimmed, "\nrequire (") || strings.Contains(trimmed, "\nrequire ") {
		return "go.mod"
	}
	if strings.HasPrefix(trimmed, "{") {
		if strings.Contains(trimmed, `"require-dev"`) || strings.Contains(trimmed, `"require"`) {
			if strings.Contains(trimmed, "laravel") || strings.Contains(trimmed, "symfony") || strings.Contains(trimmed, "php") {
				return "composer.json"
			}
			return "composer.json"
		}
		if strings.Contains(trimmed, `"dependencies"`) || strings.Contains(trimmed, `"devDependencies"`) || strings.Contains(trimmed, `"peerDependencies"`) {
			return "package.json"
		}
		return "package.json"
	}
	if strings.Contains(trimmed, "==") {
		return "requirements.txt"
	}
	return ""
}

// --- go.mod -----------------------------------------------------------------

// goLibSkills maps well-known Go module paths onto additional skills.
var goLibSkills = map[string]string{
	"gin-gonic": "REST API",
	"go-chi":    "REST API",
	"labstack":  "REST API",
	"gofiber":   "REST API",
	"gorilla":   "REST API",
	"gqlgen":    "GraphQL",
	"graphql":   "GraphQL",
	"grpc":      "Microservices",
	"kubernetes": "Kubernetes",
}

func detectGoMod(content string) (Result, error) {
	if !strings.Contains(content, "module ") {
		return Result{}, errors.New("not a valid go.mod: missing module directive")
	}
	// A Go module always implies Go.
	skills := ordered{seen: map[string]bool{}}
	skills.add("Golang")

	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "//") ||
			strings.HasPrefix(line, "module") || strings.HasPrefix(line, "go ") ||
			strings.HasPrefix(line, "require (") || line == "require" || line == "(" || line == ")" {
			continue
		}
		line = strings.TrimPrefix(line, "require ")
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		modPath := fields[0]
		if !strings.Contains(modPath, "/") || !strings.Contains(modPath, ".") {
			continue
		}
		for key, skill := range goLibSkills {
			if strings.Contains(modPath, key) {
				skills.add(skill)
			}
		}
	}
	return Result{Source: "go.mod", Skills: skills.list()}, nil
}

// --- package.json -----------------------------------------------------------

// npmSkills maps package names onto skill names.
var npmSkills = map[string]string{
	"react":         "React.js",
	"react-dom":     "React.js",
	"react-native":  "React Native",
	"next":          "Next.js",
	"vue":           "Vue.js",
	"svelte":        "Svelte",
	"angular":       "Angular",
	"typescript":    "TypeScript",
	"express":       "Express.js",
	"graphql":       "GraphQL",
	"jest":          "Jest",
	"cypress":       "Cypress",
	"playwright":    "Playwright",
	"tailwindcss":   "Tailwind",
	"vite":          "Vite",
	"bootstrap":     "Bootstrap",
	"jquery":        "jQuery",
	"mongodb":       "MongoDB",
	"mongoose":      "MongoDB",
	"redis":         "Redis",
	"pg":            "PostgreSQL",
	"mysql2":        "MySQL",
	"sequelize":     "SQL",
	"knex":          "SQL",
	"@nestjs/core":  "Nest.js",
}

func detectNpm(content string) (Result, error) {
	var doc map[string]json.RawMessage
	if err := json.Unmarshal([]byte(content), &doc); err != nil {
		return Result{}, fmt.Errorf("invalid package.json: %w", err)
	}

	skills := ordered{seen: map[string]bool{}}
	// A package.json always implies the JavaScript ecosystem.
	skills.add("JavaScript")
	skills.add("Node.js")

	for _, key := range []string{"dependencies", "devDependencies", "peerDependencies"} {
		raw, ok := doc[key]
		if !ok {
			continue
		}
		var deps map[string]string
		if err := json.Unmarshal(raw, &deps); err != nil {
			continue
		}
		for _, name := range sortedKeys(deps) {
			if skill, ok := lookup(npmSkills, name); ok {
				skills.add(skill)
			}
		}
	}
	return Result{Source: "package.json", Skills: skills.list()}, nil
}

// --- composer.json ----------------------------------------------------------

// composerSkills maps PHP package names onto skill names.
var composerSkills = map[string]string{
	"laravel/framework":          "Laravel",
	"symfony/framework-bundle":   "PHP",
	"wordpress/wordpress":        "WordPress",
	"johnpbloch/wordpress":       "WordPress",
	"wpackagist-plugin/akismet":  "WordPress",
	"guzzlehttp/guzzle":          "REST API",
}

func detectComposer(content string) (Result, error) {
	var doc map[string]json.RawMessage
	if err := json.Unmarshal([]byte(content), &doc); err != nil {
		return Result{}, fmt.Errorf("invalid composer.json: %w", err)
	}

	skills := ordered{seen: map[string]bool{}}
	skills.add("PHP")

	for _, key := range []string{"require", "require-dev"} {
		raw, ok := doc[key]
		if !ok {
			continue
		}
		var deps map[string]string
		if err := json.Unmarshal(raw, &deps); err != nil {
			continue
		}
		for _, name := range sortedKeys(deps) {
			if skill, ok := composerSkills[strings.ToLower(name)]; ok {
				skills.add(skill)
			}
			if strings.HasPrefix(strings.ToLower(name), "laravel/") {
				skills.add("Laravel")
			}
		}
	}
	return Result{Source: "composer.json", Skills: skills.list()}, nil
}

// --- requirements.txt -------------------------------------------------------

// pipSkills maps Python distributions onto skill names.
var pipSkills = map[string]string{
	"django":      "Django",
	"flask":       "Flask",
	"fastapi":     "FastAPI",
	"pandas":      "Pandas",
	"numpy":       "NumPy",
	"sqlalchemy":  "SQL",
	"psycopg2":    "PostgreSQL",
	"psycopg2-binary": "PostgreSQL",
	"pymysql":     "MySQL",
	"pymongo":     "MongoDB",
	"redis":       "Redis",
	"pytest":      "Automation Testing",
	"langchain":   "LangChain",
}

func detectPip(content string) (Result, error) {
	skills := ordered{seen: map[string]bool{}}
	skills.add("Python")

	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "-") {
			continue
		}
		name := line
		if i := strings.IndexAny(name, "=<>!;["); i >= 0 {
			name = name[:i]
		}
		name = strings.ToLower(strings.TrimSpace(name))
		name = strings.ReplaceAll(name, "_", "-")
		if name == "" {
			continue
		}
		if skill, ok := pipSkills[name]; ok {
			skills.add(skill)
		}
	}
	if len(skills.list()) <= 1 {
		return Result{}, errors.New("no recognised Python dependencies found")
	}
	return Result{Source: "requirements.txt", Skills: skills.list()}, nil
}

// --- helpers ----------------------------------------------------------------

// lookup resolves a dependency name, trying the exact key first and then the
// scope-stripped form (e.g. @angular/core -> angular).
func lookup(m map[string]string, name string) (string, bool) {
	key := strings.ToLower(strings.TrimSpace(name))
	if v, ok := m[key]; ok {
		return v, true
	}
	if strings.HasPrefix(key, "@") {
		base := strings.TrimPrefix(key, "@")
		if i := strings.Index(base, "/"); i >= 0 {
			base = base[:i]
		}
		if v, ok := m[base]; ok {
			return v, true
		}
	}
	return "", false
}

// sortedKeys returns a dependency map's keys in a stable order, so detected
// skills are added deterministically regardless of map iteration order.
func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// ordered collects unique strings while preserving first-seen order.
type ordered struct {
	items []string
	seen  map[string]bool
}

func (o *ordered) add(v string) {
	key := strings.ToLower(strings.TrimSpace(v))
	if key == "" || o.seen[key] {
		return
	}
	o.seen[key] = true
	o.items = append(o.items, v)
}

func (o *ordered) list() []string { return o.items }
