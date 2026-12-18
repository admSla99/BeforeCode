package core

import (
	"strings"
	"testing"
	"time"

	"github.com/oklog/ulid/v2"
)

// Issue #231 AC-1 (ADR 0040): a Change review is stored as reviews/<ULID>.md
// and its verdict follows from its Review findings.

func sampleReview() ChangeReview {
	return ChangeReview{
		ID:     ulid.MustParse("01JD3R0000000000000000000A"),
		Author: Person{Name: "Ada", Email: "ada@example.com"},
		At:     time.Date(2026, 12, 18, 21, 0, 0, 0, time.UTC),
		Agent:  "claude-code", Model: "opus", Round: 2, Verdict: VerdictBlocking,
		Head: "1111111111111111111111111111111111111111", Base: "2222222222222222222222222222222222222222",
		PlanBlob: "3333333333333333333333333333333333333333",
		Findings: []ReviewFinding{
			{Severity: ReviewBlocking, File: "internal/pay/pay.go", Line: 42, Text: "The refund is rounded twice."},
			{Severity: ReviewAdvice, Text: "Consider a table test."},
		},
		Summary: "One blocking problem.",
	}
}

func TestChangeReviewRoundTripsThroughItsFile(t *testing.T) {
	t.Parallel()
	want := sampleReview()

	got, err := ParseChangeReview(want.ID, EncodeChangeReview(want))
	if err != nil {
		t.Fatal(err)
	}

	if got.Round != 2 || got.Verdict != VerdictBlocking || got.Model != "opus" || got.Head != want.Head {
		t.Errorf("parsed %+v", got)
	}
	if len(got.Findings) != 2 || got.Findings[0] != want.Findings[0] || got.Findings[1] != want.Findings[1] {
		t.Errorf("findings = %+v, want %+v", got.Findings, want.Findings)
	}
	if got.Summary != want.Summary {
		t.Errorf("summary = %q", got.Summary)
	}
	if ReviewPath(ulid.MustParse("01JD3R0000000000000000000B"), want.ID) != "plans/01JD3R0000000000000000000B/reviews/01JD3R0000000000000000000A.md" {
		t.Errorf("path = %s", ReviewPath(ulid.MustParse("01JD3R0000000000000000000B"), want.ID))
	}
}

// A verdict that its findings contradict is a file nobody can trust.
func TestParseChangeReviewRefusesWhatContradictsItself(t *testing.T) {
	t.Parallel()
	for name, mutate := range map[string]func(*ChangeReview){
		"blocking without a blocking finding": func(r *ChangeReview) { r.Findings = r.Findings[1:] },
		"pass with a blocking finding":        func(r *ChangeReview) { r.Verdict = VerdictPass },
		"an unknown severity":                 func(r *ChangeReview) { r.Findings[0].Severity = "nit" },
		"a finding without text":              func(r *ChangeReview) { r.Findings[0].Text = " " },
		"no reviewed commit":                  func(r *ChangeReview) { r.Head = "" },
		"round 0":                             func(r *ChangeReview) { r.Round = 0 },
		"an unknown verdict":                  func(r *ChangeReview) { r.Verdict = "maybe" },
		"a failed review with findings":       func(r *ChangeReview) { r.Verdict = VerdictFailed },
	} {
		r := sampleReview()
		mutate(&r)
		if _, err := ParseChangeReview(r.ID, EncodeChangeReview(r)); err == nil {
			t.Errorf("%s: parsed without an error", name)
		}
	}
}

func TestParseReviewAnswerReadsTheLastJSONFence(t *testing.T) {
	t.Parallel()
	answer := "I read the diff. An example of the shape:\n\n```json\n{\"verdict\":\"pass\",\"summary\":\"example\",\"findings\":[]}\n```\n\nMy answer:\n\n```json\n" + `{"verdict":"blocking","summary":"Refunds are wrong.","findings":[{"severity":"blocking","file":"pay.go","line":7,"text":"Rounds twice."},{"severity":"advice","text":"Rename it."}]}` + "\n```\n"

	got, err := ParseReviewAnswer(answer)
	if err != nil {
		t.Fatal(err)
	}

	if got.Verdict != VerdictBlocking || got.Summary != "Refunds are wrong." || len(got.Findings) != 2 || got.Findings[0].Line != 7 {
		t.Errorf("answer = %+v", got)
	}
}

func TestParseReviewAnswerRefusesWhatItCannotRead(t *testing.T) {
	t.Parallel()
	fence := func(s string) string { return "```json\n" + s + "\n```" }
	for name, answer := range map[string]string{
		"prose":                  "Looks fine to me.",
		"an empty answer":        "",
		"a verdict of its own":   fence(`{"verdict":"great","summary":"s","findings":[]}`),
		"pass with blocking":     fence(`{"verdict":"pass","summary":"s","findings":[{"severity":"blocking","text":"x"}]}`),
		"blocking without any":   fence(`{"verdict":"blocking","summary":"s","findings":[{"severity":"advice","text":"x"}]}`),
		"an unknown field":       fence(`{"verdict":"pass","summary":"s","findings":[],"score":9}`),
		"a negative line":        fence(`{"verdict":"blocking","summary":"s","findings":[{"severity":"blocking","line":-1,"text":"x"}]}`),
		"no summary":             fence(`{"verdict":"pass","findings":[]}`),
		"a severity out of list": fence(`{"verdict":"pass","summary":"s","findings":[{"severity":"critical","text":"x"}]}`),
	} {
		if _, err := ParseReviewAnswer(answer); err == nil {
			t.Errorf("%s: read without an error", name)
		}
	}
}

func TestParseReviewAnswerTakesAPassWithAdvice(t *testing.T) {
	t.Parallel()
	got, err := ParseReviewAnswer(`{"verdict":"pass","summary":"Fine.","findings":[{"severity":"advice","file":"a.go","text":"Rename it."}]}`)
	if err != nil {
		t.Fatal(err)
	}
	if got.Verdict != VerdictPass || len(got.Blocking()) != 0 {
		t.Errorf("answer = %+v", got)
	}
}

// ADR 0040: at most 3 fix rounds, so the fourth review is the last; a failed
// round and the reviews before a pass do not count.
func TestNextReviewRoundCountsTheReviewsSinceTheLastPass(t *testing.T) {
	t.Parallel()
	r := func(v string) ChangeReview { return ChangeReview{Verdict: v} }
	for _, c := range []struct {
		name string
		have []ChangeReview
		want int
	}{
		{"the first", nil, 1},
		{"after a blocking one", []ChangeReview{r(VerdictBlocking)}, 2},
		{"a failed round is not counted", []ChangeReview{r(VerdictBlocking), r(VerdictFailed)}, 2},
		{"a pass starts over", []ChangeReview{r(VerdictBlocking), r(VerdictBlocking), r(VerdictPass)}, 1},
		{"after three blocking ones", []ChangeReview{r(VerdictBlocking), r(VerdictBlocking), r(VerdictBlocking)}, 4},
	} {
		if got := NextReviewRound(c.have); got != c.want {
			t.Errorf("%s: round = %d, want %d", c.name, got, c.want)
		}
	}
	for round, want := range map[int]bool{1: true, 2: true, 3: true, 4: false} {
		if got := FixAllowed(round); got != want {
			t.Errorf("FixAllowed(%d) = %v, want %v", round, got, want)
		}
	}
}

func TestEncodeChangeReviewKeepsTheSummaryAfterTheFrontMatter(t *testing.T) {
	t.Parallel()
	data := string(EncodeChangeReview(sampleReview()))
	if !strings.HasPrefix(data, "---\n") || !strings.HasSuffix(data, "---\n\nOne blocking problem.\n") {
		t.Errorf("file:\n%s", data)
	}
}
