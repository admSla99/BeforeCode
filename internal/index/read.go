package index

import (
	"strings"

	"github.com/oklog/ulid/v2"

	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/store"
)

// planFiles are the object IDs of the files of one plan directory that the
// index reads; everything else in it (messages, handoffs, checks) is not.
type planFiles struct {
	intent, plan string      // blob IDs, "" when the file is missing
	events       []eventFile // in ULID order
}

// eventFile is one events/<ULID>.yaml file of a plan.
type eventFile struct {
	id   ulid.ULID
	blob string
}

// collectPlanFiles picks the files the index reads from the entries of a
// plan directory, listed recursively with paths relative to it in git's
// order: intent.md and plan.md, and the files directly in events/ named
// <ULID>.yaml.
func collectPlanFiles(entries []store.Entry) planFiles {
	var f planFiles
	for _, e := range entries {
		if e.Dir {
			continue
		}
		switch e.Name {
		case "intent.md":
			f.intent = e.ID
			continue
		case "plan.md":
			f.plan = e.ID
			continue
		}
		name, ok := strings.CutPrefix(e.Name, "events/")
		if !ok || strings.Contains(name, "/") || !strings.HasSuffix(name, ".yaml") {
			continue
		}
		if eid, err := ulid.ParseStrict(strings.TrimSuffix(name, ".yaml")); err == nil {
			f.events = append(f.events, eventFile{id: eid, blob: e.ID})
		}
	}
	return f
}

// blobs returns the object IDs of the files to read.
func (f planFiles) blobs() []string {
	var ids []string
	for _, e := range f.events {
		ids = append(ids, e.blob)
	}
	for _, id := range []string{f.intent, f.plan} {
		if id != "" {
			ids = append(ids, id)
		}
	}
	return ids
}

// parsePlan builds the plan with ULID id from its files and the content of
// their blobs, without I/O. A missing or broken intent.md or event file does
// not fail the plan; bfc doctor reports those. The last activity is left to
// the caller.
func parsePlan(id ulid.ULID, f planFiles, content map[string][]byte) Plan {
	p := Plan{ID: id, Title: unreadableTitle, Labels: []string{}}
	var parsed []core.Event
	for _, e := range f.events {
		if ev, err := core.ParseEvent(e.id, content[e.blob]); err == nil {
			parsed = append(parsed, ev)
		}
	}
	if f.intent != "" {
		p.Intent = content[f.intent]
	}
	if in, err := core.ParseIntent(p.Intent); err == nil {
		p.Title = in.Title
		if in.Labels != nil {
			p.Labels = in.Labels
		}
	}
	if f.plan != "" {
		p.Plan = content[f.plan]
	}
	p.Status = core.Derive(id, parsed, f.plan)
	return p
}
