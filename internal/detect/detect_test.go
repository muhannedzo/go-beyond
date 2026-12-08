package detect

import (
	"strings"
	"testing"
)

func TestDetectPackageJSON(t *testing.T) {
	content := `{
		"name": "app",
		"dependencies": {"react": "^18", "express": "^4", "mongoose": "^7", "@angular/core": "^17"},
		"devDependencies": {"typescript": "^5", "jest": "^29"}
	}`
	res, err := Detect(content, "package.json")
	if err != nil {
		t.Fatalf("Detect returned error: %v", err)
	}
	if res.Source != "package.json" {
		t.Fatalf("source = %q, want package.json", res.Source)
	}
	for _, want := range []string{"JavaScript", "Node.js", "React.js", "Express.js", "MongoDB", "Angular", "TypeScript", "Jest"} {
		if !contains(res.Skills, want) {
			t.Fatalf("missing %q in %v", want, res.Skills)
		}
	}
}

func TestDetectComposerJSON(t *testing.T) {
	content := `{"require":{"php":">=8.1","laravel/framework":"^10.0","guzzlehttp/guzzle":"^7.0"}}`
	res, err := Detect(content, "composer.json")
	if err != nil {
		t.Fatalf("Detect returned error: %v", err)
	}
	if res.Source != "composer.json" {
		t.Fatalf("source = %q, want composer.json", res.Source)
	}
	for _, want := range []string{"PHP", "Laravel", "REST API"} {
		if !contains(res.Skills, want) {
			t.Fatalf("missing %q in %v", want, res.Skills)
		}
	}
}

func TestDetectGoMod(t *testing.T) {
	content := `module example.com/api

go 1.22

require (
	github.com/gin-gonic/gin v1.10.0
	github.com/jackc/pgx/v5 v5.5.5
)`
	res, err := Detect(content, "go.mod")
	if err != nil {
		t.Fatalf("Detect returned error: %v", err)
	}
	if !contains(res.Skills, "Golang") {
		t.Fatalf("missing Golang in %v", res.Skills)
	}
	if !contains(res.Skills, "REST API") {
		t.Fatalf("expected gin to imply REST API, got %v", res.Skills)
	}
}

func TestDetectRequirementsTxt(t *testing.T) {
	content := "Django==4.2\npandas>=2.0\npsycopg2-binary==2.9.9\n# comment\n"
	res, err := Detect(content, "requirements.txt")
	if err != nil {
		t.Fatalf("Detect returned error: %v", err)
	}
	for _, want := range []string{"Python", "Django", "Pandas", "PostgreSQL"} {
		if !contains(res.Skills, want) {
			t.Fatalf("missing %q in %v", want, res.Skills)
		}
	}
}

func TestDetectSniffsWithoutFilename(t *testing.T) {
	// A go.mod body should be recognised even with no filename hint.
	res, err := Detect("module example.com/x\n\ngo 1.22\n", "")
	if err != nil {
		t.Fatalf("Detect returned error: %v", err)
	}
	if res.Source != "go.mod" || !contains(res.Skills, "Golang") {
		t.Fatalf("sniffed result = %+v, want go.mod with Golang", res)
	}
}

func TestDetectRejectsUnknownAndInvalid(t *testing.T) {
	if _, err := Detect("just some prose", ""); err == nil {
		t.Fatalf("expected an error for an unrecognised file")
	}
	if _, err := Detect("{not valid json", "package.json"); err == nil {
		t.Fatalf("expected an error for invalid JSON")
	}
}

func contains(xs []string, want string) bool {
	for _, x := range xs {
		if strings.EqualFold(x, want) {
			return true
		}
	}
	return false
}
