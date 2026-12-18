package core

import "strings"

// EvidenceLines is the Evidence of a Handoff as lines for bfc show and the
// tasks tab, without indentation; a completing Handoff without Evidence
// says so, as one written before ADR 0039 has none.
func EvidenceLines(done bool, e Evidence) []string {
	return evidenceLines(done, e, true)
}

// EvidenceSummary is EvidenceLines without the output of each check, for the
// prompt of the plan check, which has little room.
func EvidenceSummary(done bool, e Evidence) []string {
	return evidenceLines(done, e, false)
}

func evidenceLines(done bool, e Evidence, withOutput bool) []string {
	if !e.Recorded() {
		if done {
			return []string{"Evidence: none recorded"}
		}
		return nil
	}
	lines := []string{"Evidence:"}
	for _, c := range e.Checks {
		what := c.Result
		if c.Rejects {
			what += " (rejects)"
		}
		lines = append(lines, "  "+what+"  "+c.Command)
		if withOutput && c.Output != "" {
			for _, l := range strings.Split(c.Output, "\n") {
				lines = append(lines, "    | "+l)
			}
		}
	}
	if e.NoChecks != "" {
		lines = append(lines, "  no checks: "+e.NoChecks)
	}
	for _, n := range e.NotDone {
		lines = append(lines, "  not done: "+n)
	}
	for _, f := range e.Files {
		lines = append(lines, "  file: "+f.Name+"  sha256 "+f.SHA256[:min(12, len(f.SHA256))])
	}
	return lines
}
