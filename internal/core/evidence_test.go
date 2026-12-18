package core_test

import (
	"strings"
	"testing"
	"time"

	"github.com/oklog/ulid/v2"

	"github.com/admSla99/BeforeCode/internal/core"
)

const testHash = "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08" // sha256 of "test"

// ADR 0039: a Handoff file with Evidence has checks, not_done and files in
// its front matter and reads back the same.
func TestHandoffWithEvidenceRoundTrips(t *testing.T) {
	id := ulid.MustParseStrict("01JD3K8Q2W5V7X9Y0Z1A2B3C9H")
	h := core.Handoff{
		ID: id, Author: core.Person{Name: "Jana", Email: "jana@example.com"},
		At: time.Date(2026, 11, 22, 10, 15, 0, 0, time.UTC), Task: "T-2", Done: true, Note: "Done.",
		Evidence: core.Evidence{
			Checks: []core.EvidenceCheck{
				{Command: "go test ./...", Result: "failed", Output: "FAIL\nexit status 1"},
				{Command: "go test -run New ./...", Result: "passed", Rejects: true, Output: "FAIL"},
				{Command: "Works on macOS.", Result: "unchecked"},
			},
			NotDone: []string{"The EU switch."},
			Files:   []core.EvidenceFile{{Name: "run.log", SHA256: testHash}},
		},
	}
	data := core.EncodeHandoff(h)
	for _, want := range []string{"checks:\n", "rejects: true\n", "not_done:\n", "files:\n", "sha256: " + testHash + "\n"} {
		if !strings.Contains(string(data), want) {
			t.Errorf("file lacks %q:\n%s", want, data)
		}
	}
	got, err := core.ParseHandoff(id, data)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Evidence.Checks) != 3 || got.Evidence.Checks[1] != h.Evidence.Checks[1] || got.Evidence.NotDone[0] != "The EU switch." ||
		got.Evidence.Files[0] != h.Evidence.Files[0] {
		t.Errorf("evidence = %+v", got.Evidence)
	}
}

// ADR 0039: a Handoff written before the ADR is read as one with no Evidence,
// and a completed one says so.
func TestHandoffWithoutEvidence(t *testing.T) {
	id := ulid.MustParseStrict("01JD3K8Q2W5V7X9Y0Z1A2B3C9H")
	h, err := core.ParseHandoff(id, []byte(handoffFile))
	if err != nil {
		t.Fatal(err)
	}
	if h.Evidence.Recorded() {
		t.Errorf("evidence = %+v", h.Evidence)
	}
	if got := core.EvidenceLines(true, h.Evidence); len(got) != 1 || got[0] != "Evidence: none recorded" {
		t.Errorf("lines of a completed Handoff = %q", got)
	}
	if got := core.EvidenceLines(false, h.Evidence); got != nil {
		t.Errorf("lines of a released Handoff = %q", got)
	}
}

// ADR 0039: a malformed entry is refused and the error names the field.
func TestValidateEvidenceNamesTheField(t *testing.T) {
	ok := core.EvidenceCheck{Command: "go test", Result: "passed"}
	long := strings.Repeat("x\n", core.MaxOutputLines+1)
	for name, c := range map[string]struct {
		e    core.Evidence
		want string
	}{
		"empty command":    {core.Evidence{Checks: []core.EvidenceCheck{ok, {Result: "passed"}}}, "checks[1].command"},
		"unknown result":   {core.Evidence{Checks: []core.EvidenceCheck{{Command: "x", Result: "green"}}}, "checks[0].result"},
		"too many lines":   {core.Evidence{Checks: []core.EvidenceCheck{{Command: "x", Result: "failed", Output: long}}}, "checks[0].output"},
		"too many bytes":   {core.Evidence{Checks: []core.EvidenceCheck{{Command: "x", Result: "failed", Output: strings.Repeat("x", core.MaxOutputBytes+1)}}}, "checks[0].output"},
		"unchecked output": {core.Evidence{Checks: []core.EvidenceCheck{{Command: "x", Result: "unchecked", Output: "y"}}}, "checks[0]"},
		"file name":        {core.Evidence{Files: []core.EvidenceFile{{Name: "a/b", SHA256: testHash}}}, "files[0].name"},
		"file hash":        {core.Evidence{Files: []core.EvidenceFile{{Name: "a", SHA256: "abc"}}}, "files[0].sha256"},
		"empty not done":   {core.Evidence{NotDone: []string{"a", " "}}, "not_done[1]"},
	} {
		err := core.ValidateEvidence(c.e)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err %v, want it to name %s", name, err, c.want)
		}
	}
	if err := core.ValidateEvidence(core.Evidence{Checks: []core.EvidenceCheck{ok}, NotDone: []string{"a"}}); err != nil {
		t.Errorf("a well-formed entry is refused: %v", err)
	}
}

// ADR 0039: the output keeps its end, at most 40 lines and 4 KB, without
// cutting a character in half.
func TestTrimOutputKeepsTheEnd(t *testing.T) {
	var b strings.Builder
	for i := 1; i <= 100; i++ {
		b.WriteString("line " + string(rune('0'+i%10)) + "\n")
	}
	lines := strings.Split(core.TrimOutput(b.String()), "\n")
	if len(lines) != 40 || lines[39] != "line 0" {
		t.Errorf("got %d lines, last %q", len(lines), lines[len(lines)-1])
	}
	wide := strings.Repeat("š", 3000) // 6000 bytes
	got := core.TrimOutput(wide)
	if len(got) > core.MaxOutputBytes || strings.Trim(got, "š") != "" {
		t.Errorf("got %d bytes, %q...", len(got), got[:4])
	}
	if got := core.TrimOutput("ok\r\n\r\n"); got != "ok" {
		t.Errorf("got %q", got)
	}
}

// A Handoff in the append-only plans ref may carry a short or missing hash;
// printing its Evidence must not panic, or bfc show fails for that plan in
// every clone.
func TestEvidenceLinesWithAShortHash(t *testing.T) {
	e := core.Evidence{Files: []core.EvidenceFile{{Name: "a.log", SHA256: "abc"}, {Name: "b.log"}}}
	got := strings.Join(core.EvidenceLines(true, e), "\n")
	if !strings.Contains(got, "file: a.log  sha256 abc") || !strings.Contains(got, "file: b.log") {
		t.Errorf("lines:\n%s", got)
	}
}

// A multi-byte character at the cut is kept whole, and only a character cut
// in half is dropped.
func TestTrimOutputKeepsWholeLeadingCharacters(t *testing.T) {
	got := core.TrimOutput(strings.Repeat("€", core.MaxOutputBytes)) // 3 bytes each
	if len(got) > core.MaxOutputBytes || len(got) < core.MaxOutputBytes-2 || strings.Trim(got, "€") != "" {
		t.Errorf("got %d bytes", len(got))
	}
}

// 41 lines are over the limit of 40, with or without a final newline.
func TestValidateEvidenceCountsLines(t *testing.T) {
	forty := strings.TrimSuffix(strings.Repeat("x\n", core.MaxOutputLines), "\n")
	ok := core.Evidence{Checks: []core.EvidenceCheck{{Command: "x", Result: "failed", Output: forty}}}
	if err := core.ValidateEvidence(ok); err != nil {
		t.Errorf("40 lines: %v", err)
	}
	over := core.Evidence{Checks: []core.EvidenceCheck{{Command: "x", Result: "failed", Output: forty + "\nx"}}}
	if err := core.ValidateEvidence(over); err == nil || !strings.Contains(err.Error(), "checks[0].output") {
		t.Errorf("41 lines: %v", err)
	}
}

// The summary for the plan check has the command and result, not the output.
func TestEvidenceSummaryLeavesOutTheOutput(t *testing.T) {
	e := core.Evidence{Checks: []core.EvidenceCheck{{Command: "go test", Result: "failed", Output: "FAIL: TestX"}}}
	got := strings.Join(core.EvidenceSummary(true, e), "\n")
	if !strings.Contains(got, "failed  go test") || strings.Contains(got, "FAIL: TestX") {
		t.Errorf("summary:\n%s", got)
	}
}
