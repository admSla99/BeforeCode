package core

import "fmt"

// Rigor is how much proof a plan needs before its pull request (issue #232).
// bfc knows only the names; what each asks of an agent is text in the
// implement-task skill, and the one rule the code applies is whether the
// Change review runs (ADR 0040).
type Rigor string

// The levels of Rigor.
const (
	// RigorQuick: the Change review is skipped.
	RigorQuick Rigor = "quick"
	// RigorDefault: the Change review runs, as it did before levels existed.
	RigorDefault Rigor = "default"
	// RigorCareful: as default for the runner, which opens the pull request
	// only after a pass; the skill asks an agent for more proof and for a
	// passing review before any pull request.
	RigorCareful Rigor = "careful"
)

// Rigors are the levels, from the least proof to the most.
var Rigors = []Rigor{RigorQuick, RigorDefault, RigorCareful}

// RigorSource says where the Rigor in force comes from.
type RigorSource string

// The sources of the Rigor in force, the nearest first.
const (
	RigorFromIntent  RigorSource = "intent.md"
	RigorFromConfig  RigorSource = "config.yaml"
	RigorFromDefault RigorSource = "default"
)

// ParseRigor returns the level that s names; the error names all three.
func ParseRigor(s string) (Rigor, error) {
	r := Rigor(s)
	for _, l := range Rigors {
		if r == l {
			return r, nil
		}
	}
	return "", fmt.Errorf("rigor %q must be quick, default or careful", s)
}

// RigorInForce returns the level a plan works under: the Intent's own, else
// the repository's default from config.yaml, else RigorDefault. Either may
// be empty for not set.
func RigorInForce(intent, config Rigor) (Rigor, RigorSource) {
	switch {
	case intent != "":
		return intent, RigorFromIntent
	case config != "":
		return config, RigorFromConfig
	}
	return RigorDefault, RigorFromDefault
}

// ReviewsChange reports whether the runner runs the Change review before the
// pull request: every level but quick.
func (r Rigor) ReviewsChange() bool { return r != RigorQuick }
