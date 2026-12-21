package main

import (
	"encoding/json"
	"testing"
)

// Issue #276 AC-1 and AC-2: the CLI exposes the TUI's work without changing text output.
func TestInboxWorkLifecycle(t *testing.T) {
	t.Parallel()
	dir, short, _ := claimedPlan(t)
	read := func() inboxJSON {
		t.Helper()
		var got inboxJSON
		if err := json.Unmarshal([]byte(mustBfc(t, dir, "inbox", "--json")), &got); err != nil {
			t.Fatal(err)
		}
		return got
	}
	got := read().Work
	if len(got.Yours) != 1 || got.Yours[0].ShortID != short || got.Yours[0].State != "in-progress" || len(got.Yours[0].Now) != 1 || got.Yours[0].Now[0].ID != "T-1" || (got.Yours[0].Now[0].Holder == nil || got.Yours[0].Now[0].Holder.Email != adaP.Email) || got.Yours[0].Done == nil || len(got.Yours[0].Next) != 1 || len(got.Ready) != 1 || got.Ready[0].Task.ID != "T-2" || got.Paused == nil || !got.Alone {
		t.Fatalf("claimed work: %+v", got)
	}
	mustBfc(t, dir, "handoff", short, "T-1", "-m", "Client ready.\n\nNext: retries.")
	got = read().Work
	if got.Yours == nil || len(got.Yours) != 0 || len(got.Paused) != 1 || got.Paused[0].ShortID != short || got.Paused[0].Task.State != "paused" || got.Paused[0].Note != "Client ready." {
		t.Fatalf("paused work: %+v", got)
	}
	if text := mustBfc(t, dir, "inbox"); text != "Nothing waits on you.\n" {
		t.Fatalf("text changed: %q", text)
	}
	mustBfc(t, dir, "claim", short, "T-1")
	as(t, dir, benP)
	got = read().Work
	if got.Alone || len(got.Yours) != 0 || len(got.Ready) != 1 {
		t.Fatalf("another viewer: %+v", got)
	}
}

// Issue #276 AC-1: plans without work have empty arrays, never null.
func TestInboxWorkEmpty(t *testing.T) {
	t.Parallel()
	dir := newLocalRepo(t)
	var got map[string]json.RawMessage
	if err := json.Unmarshal([]byte(mustBfc(t, dir, "inbox", "--json")), &got); err != nil {
		t.Fatal(err)
	}
	var work map[string]json.RawMessage
	if err := json.Unmarshal(got["work"], &work); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"yours", "ready", "paused"} {
		if string(work[key]) != "[]" {
			t.Errorf("%s: %s", key, work[key])
		}
	}
	if string(work["alone"]) != "true" {
		t.Errorf("alone: %s", work["alone"])
	}
}
