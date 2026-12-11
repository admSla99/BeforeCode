package main

import (
	"encoding/json"
	"strings"
	"testing"
)

// AC-1: bfc comment stores a Message without addressees, with its ref, and
// prints it in the shape of bfc ask --json.
func TestCommentWritesAMessageToNobody(t *testing.T) {
	t.Parallel()
	dir := newLocalRepo(t)
	short, id := newPlan(t, dir, "Payments")
	before := gitIn(t, dir, "rev-parse", plansRef)

	out := mustBfc(t, dir, "comment", short, "-m", "Looks right.", "--ref", "plan.md#approach", "--json")
	var got map[string]any
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, out)
	}
	c := message(t, dir, id, got["id"].(string))
	if len(c.To) != 0 || c.Ref != "plan.md#approach" || c.Body != "Looks right." || c.Author != adaP || c.ReplyTo != "" {
		t.Errorf("comment: %+v", c)
	}
	want := map[string]any{
		"id": c.ID.String(), "plan": id.String(), "short_id": short,
		"author": map[string]any{"name": "Ada Lovelace", "email": "ada@example.com"},
		"at":     c.At.UTC().Format("2006-01-02T15:04:05Z"),
		"ref":    "plan.md#approach", "body": "Looks right.",
		"options": []any{}, "recommended": nil,
	}
	gotJSON, _ := json.Marshal(got)
	wantJSON, _ := json.Marshal(want)
	if string(gotJSON) != string(wantJSON) {
		t.Errorf("JSON:\n%s\nwant:\n%s", gotJSON, wantJSON)
	}
	if gitIn(t, dir, "rev-parse", plansRef+"~1") != before {
		t.Error("bfc comment wrote more than one commit")
	}
}

// AC-1: without -m the text comes from stdin; without --json it prints the
// ULID.
func TestCommentReadsStdin(t *testing.T) {
	t.Parallel()
	dir := newLocalRepo(t)
	short, id := newPlan(t, dir, "Payments")
	out, err := bfcStdin(t, dir, "On the whole plan.\n", "comment", short)
	if err != nil {
		t.Fatalf("bfc comment: %v\n%s", err, out)
	}
	if c := message(t, dir, id, strings.TrimSpace(out)); c.Body != "On the whole plan." || c.Ref != "" || len(c.To) != 0 {
		t.Errorf("comment: %+v", c)
	}
}

// AC-2: a comment is listed under messages, never under open_questions, and
// does not keep bfc approve from approving.
func TestCommentIsNoQuestion(t *testing.T) {
	t.Parallel()
	dir, short, _ := draftWithPlan(t)
	mustBfc(t, dir, "submit", short)
	as(t, dir, benP)
	cid := strings.TrimSpace(mustBfc(t, dir, "comment", short, "--ref", "plan.md#AC-1", "-m", "Nice criterion."))

	var shown struct {
		Messages      []struct{ ID string } `json:"messages"`
		OpenQuestions []struct{ ID string } `json:"open_questions"`
	}
	if err := json.Unmarshal([]byte(mustBfc(t, dir, "show", short, "--json")), &shown); err != nil {
		t.Fatal(err)
	}
	if len(shown.Messages) != 1 || shown.Messages[0].ID != cid || len(shown.OpenQuestions) != 0 {
		t.Errorf("show --json: %+v", shown)
	}
	mustBfc(t, dir, "approve", short)
	if got := state(t, dir, short); got != "approved" {
		t.Errorf("state %s after approve with a comment", got)
	}
}

// AC-3: a ref core.CheckRef rejects and a closed plan are refused, and
// nothing is written.
func TestCommentRefusesBadRefAndClosedPlan(t *testing.T) {
	t.Parallel()
	dir := newLocalRepo(t)
	short, _ := newPlan(t, dir, "Payments")
	before := gitIn(t, dir, "rev-parse", plansRef)
	if out, err := bfcIn(t, dir, "comment", short, "--ref", "readme.md", "-m", "?"); err == nil || !strings.Contains(out, "plan.md#AC-<n>") {
		t.Errorf("bad ref: %v\n%s", err, out)
	}
	if out, err := bfcIn(t, dir, "comment", short, "-m", " "); err == nil || !strings.Contains(out, "empty") {
		t.Errorf("empty text: %v\n%s", err, out)
	}
	if gitIn(t, dir, "rev-parse", plansRef) != before {
		t.Error("a refused comment changed the plans ref")
	}
	mustBfc(t, dir, "close", short)
	before = gitIn(t, dir, "rev-parse", plansRef)
	if out, err := bfcIn(t, dir, "comment", short, "-m", "late"); err == nil || !strings.Contains(out, "closed") {
		t.Errorf("closed plan: %v\n%s", err, out)
	}
	if gitIn(t, dir, "rev-parse", plansRef) != before {
		t.Error("a comment on a closed plan changed the plans ref")
	}
}
