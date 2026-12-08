package quiz

import "testing"

func TestGenerateReturnsCuratedQuestion(t *testing.T) {
	cp := Generate(Ref{SkillID: 52, Name: "Golang"})

	if cp.Question.SkillName != "Golang" || cp.Question.SkillID != 52 {
		t.Fatalf("question = %+v, want skill Golang (52)", cp.Question)
	}
	if cp.Question.Prompt == "" || cp.Explanation == "" {
		t.Fatalf("question and explanation should not be empty")
	}
	assertWellFormed(t, cp)
}

func TestCheckGradesAnswers(t *testing.T) {
	cp := Generate(Ref{SkillID: 13, Name: "Docker"})

	ok := cp.Check(cp.Answer)
	if !ok.Correct {
		t.Fatalf("Check(%d) = %+v, want correct", cp.Answer, ok)
	}
	if ok.CorrectIndex != cp.Answer {
		t.Fatalf("correct_index = %d, want %d", ok.CorrectIndex, cp.Answer)
	}

	wrong := cp.Check((cp.Answer + 1) % len(cp.Question.Options))
	if wrong.Correct {
		t.Fatalf("Check of a wrong answer reported success")
	}
	if wrong.Explanation == "" {
		t.Fatalf("wrong feedback should still explain the answer")
	}
}

func TestGenerateUnknownSkillUsesGraphContext(t *testing.T) {
	ref := Ref{SkillID: 90001, Name: "Widgetry", Parent: "Base Foundations"}
	cp := Generate(ref)

	if cp.Question.Options[cp.Answer] != "Base Foundations" {
		t.Fatalf("answer = %q, want the parent skill", cp.Question.Options[cp.Answer])
	}
	assertWellFormed(t, cp)

	// Generation must be deterministic for the same skill.
	again := Generate(ref)
	if again.Answer != cp.Answer || again.Question.Prompt != cp.Question.Prompt {
		t.Fatalf("generation is not deterministic: %+v vs %+v", cp, again)
	}
}

func TestGenerateRootSkillWithoutParent(t *testing.T) {
	cp := Generate(Ref{SkillID: 4, Name: "Unmapped Root"})
	if len(cp.Question.Options) == 0 || cp.Question.Prompt == "" {
		t.Fatalf("expected a fallback question, got %+v", cp.Question)
	}
	assertWellFormed(t, cp)
}

// assertWellFormed checks invariants every checkpoint must satisfy.
func assertWellFormed(t *testing.T, cp Checkpoint) {
	t.Helper()
	if len(cp.Question.Options) < 2 {
		t.Fatalf("expected at least two options, got %d", len(cp.Question.Options))
	}
	if cp.Answer < 0 || cp.Answer >= len(cp.Question.Options) {
		t.Fatalf("answer index %d out of range for %d options", cp.Answer, len(cp.Question.Options))
	}
	seen := map[string]bool{}
	for _, o := range cp.Question.Options {
		if o == "" {
			t.Fatalf("option must not be empty")
		}
		if seen[o] {
			t.Fatalf("duplicate option %q in %v", o, cp.Question.Options)
		}
		seen[o] = true
	}
}
