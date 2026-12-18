package main

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	beforecode "github.com/admSla99/BeforeCode"
	"github.com/admSla99/BeforeCode/internal/core"
)

// checkSkill is the skill bfc prime check hands the agent.
const checkSkill = beforecode.SkillsDir + "/plan-check/SKILL.md"

// runPrimeCheck is bfc prime check [id]: the plan-check skill, then what a
// pull request is checked against: the plan's acceptance criteria, the
// Evidence of the completed Tasks, its Out of scope, plan.md and the shape of the result bfc check record reads
// (ADR 0015). Like bfc prime it never fails over plans and stays within
// primeLimit.
func runPrimeCheck(cmd *cobra.Command, args []string) error {
	if len(args) > 1 {
		return errors.New("bfc prime check takes at most one plan ID")
	}
	if len(args) == 0 {
		// A pull request is checked against its own plan, never the
		// Current plan by accident.
		v := gatherSkill(cmd, checkSkill)
		v.Note = "No plan is named: a pull request is checked against its own plan."
		if _, setup := openPrime(cmd); setup != "" {
			v.Note = setup
		}
		return renderCheckTopic(cmd.OutOrStdout(), checkView{topicView: v})
	}
	v := checkView{topicView: gatherTopic(cmd, args, checkSkill)}
	if v.Plan != nil {
		if s, setup := openPrime(cmd); setup == "" {
			hs, events, err := planHandoffs(cmd.Context(), s, *v.Plan)
			if err != nil {
				v.HandoffsUnread = err.Error()
			}
			for _, h := range hs {
				if events[h.ID] != "" {
					v.Handoffs = append(v.Handoffs, h)
				}
			}
		}
	}
	return renderCheckTopic(cmd.OutOrStdout(), v)
}

// checkView is what bfc prime check prints: the topic and the Handoffs of
// the plan, whose Evidence the check reads (ADR 0039).
type checkView struct {
	topicView
	// Handoffs are the plan's Handoffs that have their Event, oldest first.
	Handoffs       []core.Handoff
	HandoffsUnread string
}

// writeEvidence prints the Evidence of each completed Task, from its latest
// completing Handoff, for the check to read at every acceptance criterion.
func writeEvidence(b *strings.Builder, v checkView) {
	b.WriteString("\n### Evidence\n\n")
	b.WriteString("What each completed Task recorded in its latest completing Handoff: readings that `bfc evidence run` made (command and result; `bfc show` has their output), claims nobody checked, what is not done, files kept in the author's clone. Read it at every criterion: a passing reading of a command that exercises the criterion supports `met`; a failed reading, an unchecked claim, a missing reading or a `no checks` reason does not.\n\n")
	if v.HandoffsUnread != "" {
		b.WriteString("The Handoffs cannot be read: " + v.HandoffsUnread + "\n")
	}
	latest := map[string]core.Handoff{}
	for _, h := range v.Handoffs {
		if h.Done {
			latest[h.Task] = h
		}
	}
	n := 0
	for _, t := range core.TaskViews(v.Plan.Status, v.Plan.Plan) {
		h, ok := latest[t.ID]
		if !ok {
			continue
		}
		n++
		fmt.Fprintf(b, "#### %s, Handoff %s\n\n```\n%s\n```\n\n", t.ID, h.ID, strings.Join(core.EvidenceSummary(true, h.Evidence), "\n"))
	}
	if n == 0 {
		b.WriteString("No Task is completed with a Handoff.\n")
	}
}

// renderCheckTopic prints v as Markdown for an agent, at most primeLimit
// bytes (see fitDoc): plan.md is cut to fit, and the result shape always
// ends the output.
func renderCheckTopic(w io.Writer, v checkView) error {
	var b strings.Builder
	if !writeTopicHead(&b, v.topicView, "check") {
		_, err := io.WriteString(w, b.String())
		return err
	}
	p := v.Plan
	if p.Plan == nil {
		fmt.Fprintf(&b, "\n%s has no plan.md, so there is nothing to check the pull request against. Say so in the summary and report no criteria.\n", p.ShortID)
		_, err := io.WriteString(w, b.String())
		return err
	}
	criteria := core.Criteria(p.Plan)
	b.WriteString("\n### Acceptance criteria\n\n")
	if len(criteria) == 0 {
		b.WriteString("plan.md has no well-formed acceptance criteria.\n")
	}
	for _, c := range criteria {
		fmt.Fprintf(&b, "- %s: %s\n", c.ID, strings.ReplaceAll(c.Text, "\n", "\n  "))
	}
	writeEvidence(&b, v)
	b.WriteString("\n### Out of scope\n\n")
	if out := core.OutOfScope(p.Plan); out != "" {
		b.WriteString(out + "\n")
	} else {
		b.WriteString("plan.md says nothing under `## Out of scope`.\n")
	}
	b.WriteString("\n### plan.md\n\n")
	_, err := io.WriteString(w, fitDoc(b.String(), p.Plan, resultShape(p.ShortID, criteria), "plan.md", p.ShortID))
	return err
}

// resultShape is the result an agent stores for the criteria of plan.md,
// as bfc check record reads it.
func resultShape(shortID string, criteria []core.Criterion) string {
	var b strings.Builder
	fmt.Fprintf(&b, "\n### Result\n\nGive this JSON object on stdin to `bfc check record %s --pr <n> --head <head sha> --base <base sha>`. Give every criterion above once, each `met`, `not-met` or `cannot-verify`; `out_of_scope` is `[]` when there are none.\n\n```json\n{\n  \"criteria\": {", shortID)
	for i, c := range criteria {
		if i > 0 {
			b.WriteString(",")
		}
		fmt.Fprintf(&b, "\n    %q: \"<status>\"", c.ID)
	}
	b.WriteString("\n  },\n  \"out_of_scope\": [\"<one sentence per out-of-scope change>\"],\n  \"summary\": \"<the Markdown summary>\"\n}\n```\n")
	return b.String()
}
