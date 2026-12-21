package main

import (
	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/index"
	"github.com/admSla99/BeforeCode/internal/store"
)

// rigorView is the rigor in force of a plan and where it comes from.
type rigorView struct {
	Level  core.Rigor
	Source core.RigorSource
}

// String is "careful (intent.md)".
func (r rigorView) String() string { return string(r.Level) + " (" + string(r.Source) + ")" }

// rigorOf returns the rigor plan v works under (issue #232): the level of
// its intent.md, else rigor in the repository's config.yaml, else default.
// A config or intent.md that cannot be read sets no level, so that the next
// one down applies; the commands that read them report that problem.
func rigorOf(s *store.Store, v index.Plan) rigorView {
	cfg, _, _ := readConfig(s)
	return planRigor(v.Intent, cfg.Rigor)
}

// planRigor is core.RigorInForce for the text of an intent.md.
func planRigor(intent []byte, config core.Rigor) rigorView {
	var own core.Rigor
	if in, err := core.ParseIntent(intent); err == nil {
		own = in.Rigor
	}
	level, source := core.RigorInForce(own, config)
	return rigorView{Level: level, Source: source}
}
