package core

import (
	"strings"
	"testing"
	"time"

	"github.com/oklog/ulid/v2"
)

// skip is a reply that skips the Question q, by author, without an agent.
func skip(n byte, author Person, q byte) Message {
	m := msg(n, author, "", nil, q)
	m.Skipped = true
	return m
}

// bfc-jzrd AC-2: a skip is written with skipped: true in the front matter
// and read back; other Messages write no skipped field.
func TestEncodeMessageWritesSkipped(t *testing.T) {
	m := Message{
		Author: Person{Name: "Ada", Email: "ada@example.com"}, At: time.Date(2026, 11, 29, 9, 0, 0, 0, time.UTC),
		ReplyTo: "01JD3K8Q2W5V7X9Y0Z1A2B3C4D", Skipped: true, Body: SkipText,
	}
	want := `---
author:
  name: Ada
  email: ada@example.com
at: 2026-11-29T09:00:00Z
reply_to: 01JD3K8Q2W5V7X9Y0Z1A2B3C4D
skipped: true
---

` + SkipText + "\n"
	got := EncodeMessage(m)
	if string(got) != want {
		t.Errorf("EncodeMessage:\n%s\nwant:\n%s", got, want)
	}
	back, err := ParseMessage(ulid.ULID{}, got)
	if err != nil {
		t.Fatal(err)
	}
	if !back.Skipped {
		t.Error("skipped was not read back")
	}
	m.Skipped = false
	if strings.Contains(string(EncodeMessage(m)), "skipped") {
		t.Error("a Message that is not a skip wrote skipped")
	}
}

// bfc-jzrd AC-1: a skip answers a Question, so it no longer blocks approval.
func TestSkipAnswersAQuestion(t *testing.T) {
	msgs := []Message{
		msg(1, ben, "claude-code", []string{"ada@example.com"}, 0),
		skip(2, ada, 1),
	}
	if open := OpenQuestions(msgs); len(open) != 0 {
		t.Errorf("open Questions %v after a skip", ids(open))
	}
	if a, ok := AnswerOf(msgs, msgs[0].ID); !ok || !a.Skipped {
		t.Errorf("AnswerOf = %+v, %v; want the skip", a, ok)
	}
}

// bfc-jzrd AC-10: a real answer by the addressee written after a skip
// replaces it; a skip after a real answer does not.
func TestRealAnswerWinsOverSkip(t *testing.T) {
	q := msg(1, ben, "claude-code", []string{"ada@example.com"}, 0)
	for _, c := range []struct {
		name string
		msgs []Message
		want byte
	}{
		{"skip, then answer", []Message{q, skip(2, ada, 1), msg(3, ada, "", nil, 1)}, 3},
		{"answer, then skip", []Message{q, msg(2, ada, "", nil, 1), skip(3, ada, 1)}, 2},
		{"two skips", []Message{q, skip(2, ada, 1), skip(3, ada, 1)}, 2},
		{"skip, then discussion", []Message{q, skip(2, ada, 1), msg(3, jana, "", nil, 1)}, 2},
	} {
		a, ok := AnswerOf(c.msgs, q.ID)
		if !ok || a.ID[15] != c.want {
			t.Errorf("%s: AnswerOf = %v, %v; want %d", c.name, a.ID[15], ok, c.want)
		}
		rounds := GrillRounds(c.msgs, "ada@example.com")
		if got := rounds[0][0]; got.Answer.ID[15] != c.want || got.Skipped != got.Answer.Skipped {
			t.Errorf("%s: Grill answer %d (skipped %v), want %d", c.name, got.Answer.ID[15], got.Skipped, c.want)
		}
	}
}

// bfc-jzrd AC-7: a skip ends a round as an answer does, and the Grill
// Question is marked skipped.
func TestGrillRoundsCountSkips(t *testing.T) {
	ask := func(n byte) Message { return msg(n, ada, "claude-code", []string{"ada@example.com"}, 0) }
	msgs := []Message{ask(1), ask(2), skip(3, ada, 1), msg(4, ada, "", nil, 2), ask(5)}
	rounds := GrillRounds(msgs, "ada@example.com")
	if got := roundIDs(rounds); got != "[1+ 2+  5 ]" {
		t.Errorf("rounds %s", got)
	}
	if !rounds[0][0].Skipped || rounds[0][1].Skipped {
		t.Errorf("skipped %v %v, want true false", rounds[0][0].Skipped, rounds[0][1].Skipped)
	}
	// A real answer to 1 after 5 was asked replaces the skip but does not
	// move the round boundary.
	msgs = append(msgs, msg(6, ada, "", nil, 1))
	rounds = GrillRounds(msgs, "ada@example.com")
	if got := roundIDs(rounds); got != "[1+ 2+  5 ]" || rounds[0][0].Skipped {
		t.Errorf("after a late answer: rounds %s, skipped %v", got, rounds[0][0].Skipped)
	}
}

// bfc-jzrd AC-9: only an open Grill Question can be skipped, and only by
// the person it is addressed to.
func TestCheckSkip(t *testing.T) {
	grill := msg(1, ben, "claude-code", []string{"ada@example.com"}, 0)
	person := msg(2, ben, "", []string{"ada@example.com"}, 0)
	toAI := msg(3, ada, "claude-code", []string{"ai"}, 0)
	answered := msg(4, ben, "claude-code", []string{"ada@example.com"}, 0)
	notQuestion := msg(6, ben, "", nil, 0)
	msgs := []Message{grill, person, toAI, answered, msg(5, ada, "", nil, 4), notQuestion}
	if err := CheckSkip(msgs, grill.ID, "ada@example.com", "ADA@example.com"); err != nil {
		t.Errorf("the author skips an open Grill Question: %v", err)
	}
	for _, c := range []struct {
		name string
		id   ulid.ULID
		by   string
		want string
	}{
		{"someone else", grill.ID, "ben@example.com", "addressed"},
		{"a person's Question", person.ID, "ada@example.com", "Grill Question"},
		{"a Question to the AI", toAI.ID, "ada@example.com", "Grill Question"},
		{"not a Question", notQuestion.ID, "ada@example.com", "Grill Question"},
		{"answered", answered.ID, "ada@example.com", "answered"},
		{"missing", ulid.ULID{15: 99}, "ada@example.com", "no Message"},
	} {
		err := CheckSkip(msgs, c.id, "ada@example.com", c.by)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: CheckSkip = %v, want an error with %q", c.name, err, c.want)
		}
	}
}
