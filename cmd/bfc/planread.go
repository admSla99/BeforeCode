package main

import (
	"context"
	"errors"
	"strings"

	"github.com/oklog/ulid/v2"

	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/store"
)

// planReading is what one opening of a plan (bfc show, the TUI's detail)
// reads once: starting git is slow on Windows (plan bfc-pn5b). It travels in
// the context, so that the readers of the plan's files, of the branches and
// of the current user answer from it. It is for reading only: after a write
// to the plans ref it is out of date.
type planReading struct {
	plan ulid.ULID
	// tip is the commit of the plans ref the files were read at.
	tip string
	// refs are the handles of all plans.
	refs []core.PlanHandle
	// files are the append-only files of the plan by directory, as
	// readPlanFiles returns them.
	files map[string][]planFile
	// planMD is the object ID of plan.md, "" without one.
	planMD string

	// Read on first use.
	me     *core.Person
	listed map[string]branchNames // by remote
}

type branchNames struct{ local, theirs []string }

type planReadingKey struct{}

func readingOf(ctx context.Context) *planReading {
	r, _ := ctx.Value(planReadingKey{}).(*planReading)
	return r
}

// planFileExt is the extension of the files of each directory of a plan.
var planFileExt = map[string]string{"messages": ".md", "checks": ".md", "handoff": ".md", "reviews": ".md", "events": ".yaml"}

// readPlanDir reads the directory of the plan at the tip of the plans ref,
// with one listing and one read of the files, and returns ctx with it.
func readPlanDir(ctx context.Context, s *store.Store, plan ulid.ULID, refs []core.PlanHandle) (context.Context, error) {
	r := &planReading{plan: plan, refs: refs, files: map[string][]planFile{}, listed: map[string]branchNames{}}
	var err error
	if r.tip, err = s.Tip(ctx); err != nil {
		return nil, err
	}
	entries, err := s.EntriesBeneath(ctx, r.tip, core.PlanDir(plan))
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return nil, err
	}
	var want []string
	blobs := map[string][]string{} // by directory, in the order of its files
	for _, e := range entries {
		if e.Dir {
			continue
		}
		if e.Name == "plan.md" {
			r.planMD = e.ID
			continue
		}
		dir, name, _ := strings.Cut(e.Name, "/")
		ext, known := planFileExt[dir]
		if !known || !strings.HasSuffix(name, ext) {
			continue
		}
		id, err := ulid.ParseStrict(strings.TrimSuffix(name, ext))
		if err != nil {
			continue
		}
		r.files[dir] = append(r.files[dir], planFile{id: id})
		blobs[dir] = append(blobs[dir], e.ID)
		want = append(want, e.ID)
	}
	content, err := s.Blobs(ctx, want)
	if err != nil {
		return nil, err
	}
	for dir, ids := range blobs {
		for i, id := range ids {
			r.files[dir][i].data = content[id]
		}
	}
	return context.WithValue(ctx, planReadingKey{}, r), nil
}

// planMDID is the object ID of the plan's plan.md, or store.ErrNotFound.
func planMDID(ctx context.Context, s *store.Store, plan ulid.ULID) (string, error) {
	r := readingOf(ctx)
	if r == nil || r.plan != plan {
		return s.ObjectID(ctx, core.PlanDir(plan)+"/plan.md")
	}
	if r.planMD == "" {
		return "", store.ErrNotFound
	}
	return r.planMD, nil
}

// planTip is the tip of the plans ref, "" when it cannot be read.
func planTip(ctx context.Context, s *store.Store) string {
	if r := readingOf(ctx); r != nil {
		return r.tip
	}
	tip, _ := s.Tip(ctx)
	return tip
}

// branches is store.Branches, asked once per reading.
func branches(ctx context.Context, s *store.Store, remote string) (local, theirs []string, err error) {
	r := readingOf(ctx)
	if r != nil {
		if b, ok := r.listed[remote]; ok {
			return b.local, b.theirs, nil
		}
	}
	local, theirs, err = s.Branches(ctx, remote)
	if r != nil && err == nil {
		r.listed[remote] = branchNames{local: local, theirs: theirs}
	}
	return local, theirs, err
}

// currentID is the ULID of the Current plan, for a reader that needs no more
// of it.
func currentID(ctx context.Context, s *store.Store) (ulid.ULID, error) {
	refs, err := planRefs(ctx, s)
	if err != nil {
		return ulid.ULID{}, err
	}
	// Without the plans by ULID an ambiguous branch lists no titles; the
	// callers ignore the error.
	return currentPlanID(ctx, s, nil, refs)
}
