package main

import (
	"context"
	"errors"

	"github.com/oklog/ulid/v2"

	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/store"
)

// afterWriteKey holds a test hook, a func(), that a writer runs right after
// it stores its Event and before checkCounted, so that a test can make the
// Event skipped.
type afterWriteKey struct{}

// afterWrite runs the test hook of ctx, if there is one.
func afterWrite(ctx context.Context) {
	if hook, ok := ctx.Value(afterWriteKey{}).(func()); ok {
		hook()
	}
}

// checkCounted fails when the Event ours, just written to the plan with ID
// plan and Short ID shortID, does not count in the plan as it is now in the
// ref (ADR 0023).
func checkCounted(ctx context.Context, s *store.Store, plan ulid.ULID, shortID string, ours ulid.ULID) error {
	es, err := readEvents(ctx, s, plan)
	if err != nil {
		return err
	}
	blob, err := s.ObjectID(ctx, core.PlanDir(plan)+"/plan.md")
	if errors.Is(err, store.ErrNotFound) {
		blob, err = "", nil
	}
	if err != nil {
		return err
	}
	return core.CheckCounted(shortID, es, blob, ours)
}
