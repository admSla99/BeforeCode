package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/store"
	"github.com/spf13/cobra"
)

type firstmateSnapshot struct {
	Tip   string                           `json:"tip"`
	Plans map[string]firstmatePlanSnapshot `json:"plans"`
	Inbox []string                         `json:"inbox"`
}

type firstmatePlanSnapshot struct {
	State     core.State        `json:"state"`
	Author    string            `json:"author"`
	Answers   map[string]string `json:"answers"`
	Rounds    []string          `json:"rounds"`
	Approvals []string          `json:"approvals"`
}

func gatherFirstmateSnapshot(cmd *cobra.Command) (firstmateSnapshot, error) {
	out := firstmateSnapshot{Plans: map[string]firstmatePlanSnapshot{}, Inbox: []string{}}
	s, err := openStore(cmd)
	if err != nil {
		return out, err
	}
	out.Tip, err = s.Tip(cmd.Context())
	if errors.Is(err, store.ErrNotInitialised) {
		return out, nil
	}
	if err != nil {
		return out, err
	}
	me, err := currentUser(cmd.Context(), s)
	if err != nil {
		return out, err
	}
	views, err := loadPlansWithDocuments(cmd.Context(), s)
	if err != nil {
		return out, err
	}
	for _, p := range views {
		msgs, err := readMessages(cmd.Context(), s, p.ID)
		if err != nil {
			return out, err
		}
		entry := firstmatePlanSnapshot{State: p.Status.State, Answers: map[string]string{}}
		if strings.EqualFold(p.Status.Author.Email, me.Email) {
			entry.Author = me.Email
		}
		for _, q := range msgs {
			if q.IsQuestion() {
				if a, ok := core.AnswerOf(msgs, q.ID); ok {
					entry.Answers[q.ID.String()] = a.ID.String()
				}
			}
		}
		for _, r := range core.GrillRounds(msgs, p.Status.Author.Email) {
			if len(r.Open()) == 0 {
				entry.Rounds = append(entry.Rounds, r[0].Question.ID.String())
			}
		}
		if core.HasWork(p.Status.State) {
			events, err := readEvents(cmd.Context(), s, p.ID)
			if err != nil {
				return out, err
			}
			for _, e := range events {
				if e.Type == core.Approved && slices.ContainsFunc(p.Status.Approvers, func(email string) bool { return strings.EqualFold(email, e.Author.Email) }) {
					entry.Approvals = append(entry.Approvals, e.ID.String())
				}
			}
		}
		out.Plans[p.ShortID] = entry
	}
	waiting := gatherWaiting(cmd.Context(), s, extraEnv(cmd), &mergeCache{}, me, views)
	inbox := newInboxJSON(me, waiting, selfApproval(s))
	inbox.Work = toInboxWorkJSON(gatherWork(cmd.Context(), s, me, views))
	// The JSON objects are stable identities plus their displayed content,
	// so a changed item is new information, not just a changed list position.
	for _, list := range []any{inbox.Findings, inbox.Reviews, inbox.Submits, inbox.Questions, inbox.Merges, inbox.Work.Yours, inbox.Work.Ready, inbox.Work.Paused} {
		data, err := json.Marshal(list)
		if err != nil {
			return out, err
		}
		var items []json.RawMessage
		if err = json.Unmarshal(data, &items); err != nil {
			return out, err
		}
		for _, item := range items {
			out.Inbox = append(out.Inbox, string(item))
		}
	}
	sort.Strings(out.Inbox)
	tip, err := s.Tip(cmd.Context())
	if err != nil {
		return out, err
	}
	if tip != out.Tip {
		return out, errors.New("the Plans ref changed while reading the First mate snapshot; run the turn again")
	}
	return out, nil
}

// addOwnApprovals adds to snap the Approvals that the First mate carried out
// on the words of message since snap was taken.
func addOwnApprovals(ctx context.Context, s *store.Store, snap *firstmateSnapshot, message string) error {
	tip, err := s.Tip(ctx)
	if errors.Is(err, store.ErrNotInitialised) || err == nil && tip == snap.Tip {
		return nil
	}
	if err != nil {
		return err
	}
	views, err := loadPlans(ctx, s)
	if err != nil {
		return err
	}
	for _, p := range views {
		entry, known := snap.Plans[p.ShortID]
		if !known || !core.HasWork(p.Status.State) {
			continue
		}
		events, err := readEvents(ctx, s, p.ID)
		if err != nil {
			return err
		}
		for _, e := range events {
			if e.Type == core.Approved && e.Words != "" && !slices.Contains(entry.Approvals, e.ID.String()) && quotes(message, e.Words) {
				entry.Approvals = append(entry.Approvals, e.ID.String())
			}
		}
		snap.Plans[p.ShortID] = entry
	}
	return nil
}

func firstmateChanges(old, now firstmateSnapshot) (string, bool) {
	var b strings.Builder
	b.WriteString("Changes in the Plans ref since your last turn:\n")
	wake := false
	ids := make([]string, 0, len(now.Plans))
	for id := range now.Plans {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		p := now.Plans[id]
		before, exists := old.Plans[id]
		if !exists {
			fmt.Fprintf(&b, "- %s state: new -> %s\n", id, p.State)
		} else if before.State != p.State {
			fmt.Fprintf(&b, "- %s state: %s -> %s\n", id, before.State, p.State)
		}
		questions := make([]string, 0, len(p.Answers))
		for q := range p.Answers {
			questions = append(questions, q)
		}
		sort.Strings(questions)
		for _, q := range questions {
			if before.Answers[q] != p.Answers[q] {
				fmt.Fprintf(&b, "- %s Question %s answered (reply %s)\n", id, q, p.Answers[q])
				wake = wake || p.Author != ""
			}
		}
		for _, r := range p.Rounds {
			if !slices.Contains(before.Rounds, r) {
				fmt.Fprintf(&b, "- %s Grill round %s finished\n", id, r)
				wake = wake || p.Author != ""
			}
		}
		for _, approval := range p.Approvals {
			if !slices.Contains(before.Approvals, approval) {
				fmt.Fprintf(&b, "- %s Approval %s arrived\n", id, approval)
				wake = wake || p.Author != ""
			}
		}
	}
	removed := []string{}
	for id := range old.Plans {
		if _, ok := now.Plans[id]; !ok {
			removed = append(removed, id)
		}
	}
	sort.Strings(removed)
	for _, id := range removed {
		fmt.Fprintf(&b, "- %s is no longer in the Plans ref\n", id)
	}
	for _, item := range now.Inbox {
		if !slices.Contains(old.Inbox, item) {
			fmt.Fprintf(&b, "- New Inbox item: %s\n", item)
		}
	}
	if b.String() == "Changes in the Plans ref since your last turn:\n" {
		b.WriteString("None.\n")
	}
	// With no prior snapshot, opening a clone establishes a baseline rather
	// than treating every historical answer or Approval as a new trigger.
	return b.String(), wake && (old.Tip != "" || len(old.Plans) > 0)
}
