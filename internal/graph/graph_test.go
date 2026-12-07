package graph

import "testing"

const sample = `[
  {"id": 7,  "name": "JavaScript", "parent_id": null},
  {"id": 26, "name": "TypeScript", "parent_id": 7},
  {"id": 9,  "name": "React.js",   "parent_id": 7}
]`

func TestParseAndTraverse(t *testing.T) {
	g, err := Parse([]byte(sample))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if g.Size() != 3 {
		t.Fatalf("Size() = %d, want 3", g.Size())
	}

	js, ok := g.ByName("javascript") // case-insensitive lookup
	if !ok || js.ID != 7 {
		t.Fatalf("ByName(javascript) = %+v, %v; want id 7", js, ok)
	}

	if got := g.Depth(9); got != 1 {
		t.Fatalf("Depth(React.js) = %d, want 1", got)
	}
	anc := g.Ancestors(9)
	if len(anc) != 1 || anc[0].ID != 7 {
		t.Fatalf("Ancestors(React.js) = %+v, want [JavaScript]", anc)
	}
	if kids := g.Children(7); len(kids) != 2 {
		t.Fatalf("Children(JavaScript) = %d, want 2", len(kids))
	}
	if parent, ok := g.Parent(26); !ok || parent.ID != 7 {
		t.Fatalf("Parent(TypeScript) = %+v, %v; want JavaScript", parent, ok)
	}
}

func TestOrphanBecomesRoot(t *testing.T) {
	g, err := Parse([]byte(`[{"id": 1, "name": "A", "parent_id": 999}]`))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(g.Roots()) != 1 {
		t.Fatalf("orphan should be treated as a root, got %d roots", len(g.Roots()))
	}
}
