package core

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

// The results of a Check in a Handoff's Evidence (ADR 0039).
const (
	CheckPassed    = "passed"
	CheckFailed    = "failed"
	CheckUnchecked = "unchecked"
)

// Limits of the output a Check keeps in the plans ref (ADR 0039).
const (
	MaxOutputLines = 40
	MaxOutputBytes = 4096
)

// EvidenceCheck is one entry of the Evidence of a Handoff. A reading that
// bfc evidence run made has the command it ran; an unchecked claim has the
// claim as its command, the result unchecked and no output.
type EvidenceCheck struct {
	Command string `yaml:"command" json:"command"`
	Result  string `yaml:"result" json:"result"`
	// Rejects is true for a run against code a new test should reject; its
	// result is passed when the command failed.
	Rejects bool   `yaml:"rejects" json:"rejects"`
	Output  string `yaml:"output" json:"output"`
}

// EvidenceFile is a file kept in the clone under
// .git/beforecode/evidence/<Short ID>/T-<n>/; the Handoff names it and its
// hash, never its content.
type EvidenceFile struct {
	Name   string `yaml:"name" json:"name"`
	SHA256 string `yaml:"sha256" json:"sha256"`
}

// Evidence is what a completing Handoff records about its Task (ADR 0039).
// A Handoff written before the ADR has none.
type Evidence struct {
	Checks  []EvidenceCheck `yaml:"checks,omitempty" json:"checks,omitempty"`
	NotDone []string        `yaml:"not_done,omitempty" json:"not_done,omitempty"`
	Files   []EvidenceFile  `yaml:"files,omitempty" json:"files,omitempty"`
	// NoChecks is the reason a completing Handoff has no reading.
	NoChecks string `yaml:"no_checks,omitempty" json:"no_checks,omitempty"`
}

// Recorded reports whether the Handoff recorded any Evidence.
func (e Evidence) Recorded() bool {
	return len(e.Checks) > 0 || len(e.NotDone) > 0 || len(e.Files) > 0 || e.NoChecks != ""
}

// Readings returns the entries that bfc evidence run made, without the
// unchecked claims.
func (e Evidence) Readings() []EvidenceCheck {
	var out []EvidenceCheck
	for _, c := range e.Checks {
		if c.Result != CheckUnchecked {
			out = append(out, c)
		}
	}
	return out
}

var sha256Hex = regexp.MustCompile(`^[0-9a-f]{64}$`)

// ValidateEvidence refuses a malformed entry and names its field, such as
// "checks[1].result".
func ValidateEvidence(e Evidence) error {
	for i, c := range e.Checks {
		field := fmt.Sprintf("checks[%d]", i)
		switch {
		case strings.TrimSpace(c.Command) == "":
			return fmt.Errorf("%s.command is empty", field)
		case c.Result != CheckPassed && c.Result != CheckFailed && c.Result != CheckUnchecked:
			return fmt.Errorf("%s.result %q is not passed, failed or unchecked", field, c.Result)
		case c.Result == CheckUnchecked && (c.Rejects || c.Output != ""):
			return fmt.Errorf("%s: an unchecked claim has no rejects and no output", field)
		case (c.Output != "" && len(strings.Split(c.Output, "\n")) > MaxOutputLines) || len(c.Output) > MaxOutputBytes:
			return fmt.Errorf("%s.output is longer than %d lines or %d bytes", field, MaxOutputLines, MaxOutputBytes)
		}
	}
	for i, f := range e.Files {
		field := fmt.Sprintf("files[%d]", i)
		switch {
		case f.Name == "" || strings.ContainsAny(f.Name, `/\`):
			return fmt.Errorf("%s.name %q is not a file name", field, f.Name)
		case !sha256Hex.MatchString(f.SHA256):
			return fmt.Errorf("%s.sha256 is not 64 lower-case hex digits", field)
		}
	}
	for i, n := range e.NotDone {
		if strings.TrimSpace(n) == "" {
			return fmt.Errorf("not_done[%d] is empty", i)
		}
	}
	return nil
}

// CheckEvidence refuses a completing Handoff without a reading unless it
// gives the reason, as bfc done --skip-check does (ADR 0035, ADR 0039).
func CheckEvidence(done bool, e Evidence, noChecksGiven bool) error {
	if noChecksGiven && strings.TrimSpace(e.NoChecks) == "" {
		return fmt.Errorf("--no-checks needs a reason")
	}
	if done && len(e.Readings()) == 0 && e.NoChecks == "" {
		return fmt.Errorf("no reading of this Task: run the checks with bfc evidence run -- <command>, or give --no-checks \"<reason>\"")
	}
	return nil
}

// TrimOutput keeps the end of out within MaxOutputLines lines and
// MaxOutputBytes bytes, cutting at a character boundary.
func TrimOutput(out string) string {
	out = strings.TrimRight(strings.ReplaceAll(out, "\r\n", "\n"), "\n")
	lines := strings.Split(out, "\n")
	if len(lines) > MaxOutputLines {
		lines = lines[len(lines)-MaxOutputLines:]
	}
	out = strings.Join(lines, "\n")
	if len(out) > MaxOutputBytes {
		out = out[len(out)-MaxOutputBytes:]
		for len(out) > 0 && !utf8.RuneStart(out[0]) {
			out = out[1:]
		}
	}
	return out
}
