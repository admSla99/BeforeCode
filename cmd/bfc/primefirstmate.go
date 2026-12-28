package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	beforecode "github.com/admSla99/BeforeCode"
	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/index"
)

// firstmateSkill is the skill bfc prime firstmate hands the agent.
const firstmateSkill = beforecode.SkillsDir + "/firstmate/SKILL.md"

// The caps that keep bfc prime firstmate within primeLimit (ADR 0044 decision
// 2). The plans and the runner's plans are cut to a few short lines, so that
// the Inbox always gets firstmateInboxMin bytes: a repository's long copy of
// the skill is cut, not what waits on the developer.
const (
	firstmatePlans    = 8
	firstmateRunner   = 4
	firstmateLine     = 180
	firstmateInboxMin = 2 << 10
	firstmateBody     = 400
)

// firstmateView is what bfc prime firstmate prints, gathered by
// gatherFirstmate.
type firstmateView struct {
	Skill []byte
	// Setup says how to set BeforeCode up, or why the plans cannot be read;
	// then nothing else is known.
	Setup    string
	Identity core.Person
	// Plans are the plans the developer authors or holds a Claim on, that
	// are not done or closed, as listed lines.
	Plans []firstmatePlan
	Inbox inboxJSON
	// Runner is the runner's plans, nil while no runner is alive.
	Runner []statusPlan
}

// firstmatePlan is one of the developer's plans with what it waits for.
type firstmatePlan struct {
	ShortID, Title string
	State          core.State
	// By is the author when it is not the developer, who then holds a Claim.
	By    string
	Waits string
}

// runPrimeFirstmate is bfc prime firstmate: the First mate's skill and the
// developer's context. Like bfc prime it reads only this clone and never
// fails over plans.
func runPrimeFirstmate(cmd *cobra.Command, args []string) error {
	if len(args) > 0 {
		return errors.New("bfc prime firstmate takes no argument")
	}
	return renderFirstmate(cmd.OutOrStdout(), gatherFirstmate(cmd))
}

// gatherFirstmate collects the context of the First mate. Problems become
// Setup, never an error.
func gatherFirstmate(cmd *cobra.Command) firstmateView {
	ctx := cmd.Context()
	v := firstmateView{Skill: gatherSkill(cmd, firstmateSkill).Skill}
	s, setup := openPrime(cmd)
	if setup != "" {
		v.Setup = setup
		return v
	}
	v.Identity, _ = currentUser(ctx, s)
	views, err := loadPlansWithDocuments(ctx, s)
	if err != nil {
		v.Setup = "The plans cannot be read: " + err.Error()
		return v
	}
	var d runDir
	d, err = runDirOf(ctx, s)
	_, alive, lockErr := d.readLock(staleAfter)
	if err == nil && lockErr == nil && alive {
		v.Runner = runnerPlans(d, views)
	}
	for _, p := range views {
		if !core.Waits(p.Status.State) || !ofDeveloper(p, v.Identity) {
			continue
		}
		var open []core.Message
		if msgs, err := readMessages(ctx, s, p.ID); err == nil {
			open = core.OpenQuestions(msgs)
		}
		fp := firstmatePlan{ShortID: p.ShortID, Title: p.Title, State: p.Status.State, Waits: waitsFor(p, open, v.Identity)}
		if !strings.EqualFold(p.Status.Author.Email, v.Identity.Email) {
			fp.By = p.Status.Author.Email
		}
		v.Plans = append(v.Plans, fp)
	}
	waiting := gatherWaiting(ctx, s, extraEnv(cmd), &mergeCache{}, v.Identity, views)
	v.Inbox = newInboxJSON(v.Identity, waiting, selfApproval(s))
	v.Inbox.Work = toInboxWorkJSON(gatherWork(ctx, s, v.Identity, views))
	return v
}

// ofDeveloper says whether me authors p or holds a Claim on one of its Tasks.
func ofDeveloper(p index.Plan, me core.Person) bool {
	if strings.EqualFold(p.Status.Author.Email, me.Email) {
		return true
	}
	for _, ts := range p.Status.Tasks {
		if ts.State == core.TaskClaimed && strings.EqualFold(ts.Claim.Holder.Email, me.Email) {
			return true
		}
	}
	return false
}

// waitsFor says in one phrase what the plan p waits for, from its state, its
// open Questions and its Tasks.
func waitsFor(p index.Plan, open []core.Message, me core.Person) string {
	st := p.Status
	switch st.State {
	case core.StateDraft:
		if q := questionsWait(open, me); q != "" {
			return q
		}
		if p.Plan == nil {
			return "plan.md, written after the Grill; no Question is open"
		}
		return "its author to submit it"
	case core.StateInReview:
		if q := questionsWait(open, me); q != "" {
			return q + ", which keep it from approval"
		}
		return fmt.Sprintf("Approval: %d of %d given", len(st.Approvers), max(st.RequiredApprovals, 1))
	case core.StateApproved:
		if strings.EqualFold(st.Author.Email, me.Email) {
			return "the runner: `bfc run " + p.ShortID + " --background`"
		}
		return "a Claim on its first Task"
	case core.StateInProgress:
		return tasksWait(core.TaskViews(st, p.Plan), me)
	}
	return string(st.State)
}

// questionsWait counts the open Questions by who they are addressed to.
func questionsWait(open []core.Message, me core.Person) string {
	var who []string
	count := map[string]int{}
	for _, q := range open {
		for _, to := range q.To {
			to = strings.ToLower(to)
			if count[to] == 0 {
				who = append(who, to)
			}
			count[to]++
		}
	}
	var parts []string
	for _, to := range who {
		name := to
		if strings.EqualFold(to, me.Email) {
			name += " (your developer)"
		}
		parts = append(parts, fmt.Sprintf("%d open %s to %s", count[to], plural(count[to], "Question"), name))
	}
	return strings.Join(parts, ", ")
}

// tasksWait says how far the Tasks are and what each unfinished one waits for.
func tasksWait(tasks []core.TaskView, me core.Person) string {
	done := 0
	var waits []string
	for _, t := range tasks {
		switch t.State {
		case core.TaskCompleted:
			done++
		case core.TaskClaimed:
			waits = append(waits, t.Holder.Email+" to finish "+t.ID)
		case core.TaskPaused:
			waits = append(waits, "a new Claim on "+t.ID+" (Paused)")
		default:
			waits = append(waits, "a Claim on "+t.ID)
		}
	}
	if len(tasks) == 0 {
		return "its Tasks"
	}
	if len(waits) == 0 {
		return fmt.Sprintf("%d/%d Tasks completed; the Change review, the pull request and its merge", done, len(tasks))
	}
	if len(waits) > 2 {
		waits = append(waits[:2], fmt.Sprintf("%d more", len(waits)-2))
	}
	return fmt.Sprintf("%d/%d Tasks completed; %s", done, len(tasks), strings.Join(waits, ", "))
}

// renderFirstmate prints v as Markdown for the First mate, at most
// primeLimit bytes: the skill, who the developer is, their plans, the
// runner's plans, then the Inbox as bfc inbox --json prints it.
func renderFirstmate(w io.Writer, v firstmateView) error {
	skill := withoutFrontMatter(string(v.Skill))
	if v.Setup != "" {
		_, err := io.WriteString(w, cutAtLine(skill, primeLimit-len(v.Setup)-64)+"\n## Setup\n\n"+v.Setup+"\n")
		return err
	}
	var ctx strings.Builder
	fmt.Fprintf(&ctx, "\n## Your developer\n\nThe git author of this clone, who talks to you: %s <%s>.\n", orDash(v.Identity.Name), orDash(v.Identity.Email))
	writeFirstmatePlans(&ctx, v)
	writeRunnerPlans(&ctx, v)
	ctx.WriteString("\n## Inbox\n\nWhat waits on your developer, as `bfc inbox --json` prints it:\n\n")

	if room := primeLimit - ctx.Len() - firstmateInboxMin; len(skill) > room {
		note := "\nThe skill is cut here; read all of it in `" + firstmateSkill + "`.\n"
		skill = cutAtLine(skill, room-len(note)) + note
	}
	inbox := fitInbox(v.Inbox, primeLimit-len(skill)-ctx.Len())
	_, err := io.WriteString(w, skill+ctx.String()+inbox)
	return err
}

func writeFirstmatePlans(b *strings.Builder, v firstmateView) {
	b.WriteString("\n## Their plans\n\nThe plans your developer authors or holds a Claim on, not done or closed, with what each waits for:\n\n")
	if len(v.Plans) == 0 {
		b.WriteString("None. A new idea starts with `bfc new --no-edit \"<title>\"`.\n")
		return
	}
	for i, p := range v.Plans {
		if i == firstmatePlans {
			fmt.Fprintf(b, "- … and %d more: `bfc list --json`\n", len(v.Plans)-i)
			return
		}
		state := string(p.State)
		if p.By != "" {
			state += ", by " + p.By
		}
		b.WriteString(clip(fmt.Sprintf("- %s %s (%s): waits for %s", p.ShortID, clip(p.Title, 60), state, p.Waits), firstmateLine) + "\n")
	}
}

func writeRunnerPlans(b *strings.Builder, v firstmateView) {
	if len(v.Runner) == 0 {
		return
	}
	b.WriteString("\n## The runner\n\nThe runner of this clone is alive. Its plans, with the crewmates it started:\n\n")
	for i, p := range v.Runner {
		if i == firstmateRunner {
			fmt.Fprintf(b, "- … and %d more: `bfc run status --json`\n", len(v.Runner)-i)
			return
		}
		line := fmt.Sprintf("- %s %s: %s", p.ShortID, clip(p.Title, 60), p.State)
		if at := crewmatesAt(p); at != "" {
			line += ", " + at
		}
		if p.Message != "" {
			line += ": " + p.Message
		}
		b.WriteString(clip(line, firstmateLine) + "\n")
	}
}

// crewmatesAt says which Tasks of the plan a Crewmate works on, which are
// stopped and which are stuck, "" when none.
func crewmatesAt(p statusPlan) string {
	if p.State != runRunning {
		return ""
	}
	var ids, stopped, stuck, parts []string
	queued := map[string][]string{} // by why they wait
	for _, t := range p.Tasks {
		if t.Running {
			ids = append(ids, t.Task)
		}
		if t.Stopped {
			stopped = append(stopped, t.Task)
		}
		if t.Stuck {
			stuck = append(stuck, t.Task)
		}
		if t.Queued != nil {
			queued[t.Queued.text()] = append(queued[t.Queued.text()], t.Task)
		}
	}
	switch len(ids) {
	case 0:
	case 1:
		parts = append(parts, "a crewmate at work on "+ids[0])
	default:
		parts = append(parts, "crewmates at work on "+strings.Join(ids, ", "))
	}
	if len(stopped) > 0 {
		parts = append(parts, "the one of "+strings.Join(stopped, ", ")+" is stopped")
	}
	if len(stuck) > 0 {
		parts = append(parts, "the one of "+strings.Join(stuck, ", ")+" is stuck")
	}
	for _, why := range slices.Sorted(maps.Keys(queued)) {
		parts = append(parts, strings.Join(queued[why], ", ")+" "+why)
	}
	return strings.Join(parts, ", ")
}

// fitInbox returns in as a fenced JSON block within budget bytes: the longest
// list loses its last item until it fits, and a note says how many the
// block leaves out. A Question's text is cut to firstmateBody.
func fitInbox(in inboxJSON, budget int) string {
	for i := range in.Questions {
		in.Questions[i].Body = clip(in.Questions[i].Body, firstmateBody)
	}
	cut := 0
	for {
		block := inboxBlock(in, cut)
		if len(block) <= budget || !in.dropLast() {
			return block
		}
		cut++
	}
}

func inboxBlock(in inboxJSON, cut int) string {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(in) // plain strings and numbers: it cannot fail
	out := "```json\n" + buf.String() + "```\n"
	if cut > 0 {
		is := "items are"
		if cut == 1 {
			is = "item is"
		}
		out += fmt.Sprintf("\n%d more %s left out here: run `bfc inbox --json` for all of it.\n", cut, is)
	}
	return out
}

// dropLast removes the last item of the longest list and reports whether
// there was one.
func (in *inboxJSON) dropLast() bool {
	lens := []int{len(in.Findings), len(in.Reviews), len(in.Questions), len(in.Merges), len(in.Blocked), len(in.Work.Yours), len(in.Work.Ready), len(in.Work.Paused), len(in.Submits)}
	switch i := slices.Index(lens, slices.Max(lens)); {
	case lens[i] == 0:
		return false
	case i == 0:
		in.Findings = in.Findings[:lens[0]-1]
	case i == 1:
		in.Reviews = in.Reviews[:lens[1]-1]
	case i == 2:
		in.Questions = in.Questions[:lens[2]-1]
	case i == 3:
		in.Merges = in.Merges[:lens[3]-1]
	case i == 4:
		in.Blocked = in.Blocked[:lens[4]-1]
	case i == 5:
		in.Work.Yours = in.Work.Yours[:lens[5]-1]
	case i == 6:
		in.Work.Ready = in.Work.Ready[:lens[6]-1]
	case i == 7:
		in.Work.Paused = in.Work.Paused[:lens[7]-1]
	default:
		in.Submits = in.Submits[:lens[8]-1]
	}
	return true
}
