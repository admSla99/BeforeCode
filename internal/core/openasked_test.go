package core

import (
	"testing"

	"github.com/oklog/ulid/v2"
)

// Plan bfc-sq6g AC-7, AC-8: which open Questions of an agent are about the
// same part of the plan and to the same person.
func TestAskedAlready(t *testing.T) {
	t.Parallel()
	qID := ulid.MustParse("01JEKQ0000000000000000AAAA")
	aID := ulid.MustParse("01JEKR0000000000000000BBBB")
	ana := Person{Email: "ana@example.com"}
	open := func(ref string, to ...string) []Message {
		return []Message{{ID: qID, Agent: "claude-code", To: to, Ref: ref, Body: "Which format?"}}
	}
	cases := []struct {
		name string
		msgs []Message
		to   []string
		ref  string
		want bool
	}{
		{"the same part", open("plan.md#AC-1", ana.Email), []string{ana.Email}, "plan.md#AC-1", true},
		{"the address in another case", open("plan.md#AC-1", ana.Email), []string{"ANA@example.com"}, "plan.md#AC-1", true},
		{"one of several addressees", open("", AI, ana.Email), []string{"ben@example.com", ana.Email}, "", true},
		{"the open one names no part", open("", ana.Email), []string{ana.Email}, "plan.md#AC-1", true},
		{"the new one names no part", open("intent.md", ana.Email), []string{ana.Email}, "", true},
		{"the open one is about all of plan.md", open("plan.md", ana.Email), []string{ana.Email}, "plan.md#AC-1", true},
		{"the new one is about all of plan.md", open("plan.md#AC-1", ana.Email), []string{ana.Email}, "plan.md", true},
		{"another criterion", open("plan.md#AC-1", ana.Email), []string{ana.Email}, "plan.md#AC-10", false},
		{"another document", open("intent.md", ana.Email), []string{ana.Email}, "plan.md", false},
		{"another person", open("", ana.Email), []string{"ben@example.com"}, "", false},
		{"both to ai", open("", AI, ana.Email), []string{AI}, "", false},
		{"a person asked", []Message{{ID: qID, To: []string{ana.Email}, Body: "?"}}, []string{ana.Email}, "", false},
		{"answered", append(open("", ana.Email), Message{ID: aID, Author: ana, ReplyTo: qID.String(), Body: "JSON"}), []string{ana.Email}, "", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if got := AskedAlready(c.msgs, c.to, c.ref); (len(got) == 1) != c.want {
				t.Errorf("AskedAlready = %+v, want the Question: %v", got, c.want)
			}
		})
	}
}
