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

// implementSkill is the skill bfc prime implement hands the agent.
const implementSkill = beforecode.SkillsDir + "/implement-task/SKILL.md"

// implementView is what bfc prime implement prints: the topic, the git
// author of this clone and the Task asked for.
type implementView struct {
	topicView
	Me core.Person
	// Task is the Task named on the command line, "" for the one bfc
	// chooses (chooseTask).
	Task string
	// Handoffs are the plan's Handoffs that have their Event, oldest first.
	Handoffs []core.Handoff
	// Messages are the plan's Messages, for the Questions the Task's
	// Handoffs name (issue #224); nil when they cannot be read.
	Messages []core.Message
	// Unread says why the Handoffs cannot be read.
	Unread string
	// AutoCheck is check.run: auto in the repository's config: once every
	// Task is completed, the agent runs bfc check run after the pull
	// request (plan bfc-0q9e).
	AutoCheck bool
	// Rigor is the level the plan works under (issue #232); its zero value
	// serves the skill whole.
	Rigor rigorView
}

// runPrimeImplement is bfc prime implement [id] [T-n]: the implement-task
// skill, then the Task to work on with its acceptance criteria, plan.md and
// its Handoffs. Like bfc prime it reads only this clone, claims nothing,
// never fails over plans and stays within primeLimit.
func runPrimeImplement(cmd *cobra.Command, args []string) error {
	if len(args) > 2 {
		return errors.New("bfc prime implement takes at most a plan ID and a Task ID")
	}
	query, task, err := claimArgs(args)
	if err != nil {
		return err
	}
	var planArgs []string
	if query != "" {
		planArgs = []string{query}
	}
	v := implementView{topicView: gatherTopic(cmd, planArgs, implementSkill), Task: task}
	if v.Plan == nil {
		return renderImplementTopic(cmd.OutOrStdout(), v)
	}
	s, setup := openPrime(cmd)
	if setup != "" {
		v.Unread = setup
		return renderImplementTopic(cmd.OutOrStdout(), v)
	}
	ctx := cmd.Context()
	v.Me, _ = currentUser(ctx, s)
	if cfg, _, err := readConfig(s); err == nil {
		v.AutoCheck = cfg.AutoCheck()
	}
	v.Rigor = rigorOf(s, *v.Plan)
	hs, events, err := planHandoffs(ctx, s, *v.Plan)
	if err != nil {
		v.Unread = err.Error()
	}
	for _, h := range hs {
		if events[h.ID] != "" {
			v.Handoffs = append(v.Handoffs, h)
		}
	}
	v.Messages, _ = readMessages(ctx, s, v.Plan.ID)
	return renderImplementTopic(cmd.OutOrStdout(), v)
}

// chooseTask returns the Task to work on: the one named (task), else the
// one me holds, else the one bfc claim without a Task would take. why says
// which rule chose it; ok is false when there is none.
func chooseTask(tasks []core.TaskView, me core.Person, task string, blocked map[string][]core.Message) (t core.TaskView, why string, ok bool) {
	if task != "" {
		for _, t := range tasks {
			if t.ID == task {
				return t, "you named it", true
			}
		}
		return core.TaskView{}, "", false
	}
	for _, t := range tasks {
		if t.State == core.TaskClaimed && me.Email != "" && strings.EqualFold(t.Holder.Email, me.Email) {
			return t, "you hold it", true
		}
	}
	for _, want := range []core.TaskState{core.TaskOpen, core.TaskPaused} {
		for _, t := range tasks {
			if t.State == want && len(blocked[t.ID]) == 0 {
				return t, "you hold no Task of this plan, so it is the next one `bfc claim` would take (first open, then first Paused)", true
			}
		}
	}
	return core.TaskView{}, "", false
}

// renderImplementTopic prints v as Markdown for an agent, at most
// primeLimit bytes (see fitDoc): plan.md is cut to fit, and the Task's
// Handoffs always end the output.
func renderImplementTopic(w io.Writer, v implementView) error {
	var b strings.Builder
	if v.Rigor.Level != "" {
		v.Skill = []byte(skillForRigor(string(v.Skill), v.Rigor.Level))
	}
	if v.Plan == nil && v.Note == "There is no Current plan." {
		v.Note += " Run `bfc start <id>` only when the user asks to work on that plan; it switches the branch."
	}
	if !writeTopicHead(&b, v.topicView, "implement") {
		_, err := io.WriteString(w, b.String())
		return err
	}
	p := v.Plan
	fmt.Fprintf(&b, "- Author: %s <%s>\n", orDash(p.Status.Author.Name), orDash(p.Status.Author.Email))
	if v.Rigor.Level != "" {
		fmt.Fprintf(&b, "- Rigor: %s\n", v.Rigor)
	}
	note := func(text string) error {
		b.WriteString("\n" + text + "\n")
		_, err := io.WriteString(w, b.String())
		return err
	}
	if !core.HasWork(p.Status.State) {
		return note(fmt.Sprintf("%s is %s, not approved or in-progress: do not implement it. It needs a Gate, which the user takes in the `bfc` TUI.", p.ShortID, p.Status.State))
	}
	tasks := core.TaskViews(p.Status, p.Plan)
	if len(tasks) == 0 {
		return note(fmt.Sprintf("%s has no Tasks in plan.md, so there is nothing to claim. Tell the user; adding Tasks is the author's change to plan.md.", p.ShortID))
	}
	done := true
	for _, t := range tasks {
		done = done && t.State == core.TaskCompleted
	}
	if done {
		text := doneNote(p.ShortID, v.Rigor.Level)
		if v.AutoCheck {
			text += "\n\n" + autoCheckNote(p.ShortID)
		}
		return note(text)
	}
	t, why, ok := chooseTask(tasks, v.Me, v.Task, core.BlockedTasks(p.Status, v.Handoffs, v.Messages))
	if !ok && v.Task != "" {
		var list strings.Builder
		for _, t := range tasks {
			fmt.Fprintf(&list, "- %s: %s\n", t.ID, firstLine(t.Text))
		}
		return note(fmt.Sprintf("%s is not a Task of %s. Its Tasks:\n\n%s", v.Task, p.ShortID, strings.TrimSuffix(list.String(), "\n")))
	}
	if !ok {
		return note(fmt.Sprintf("Every Task of %s that is not completed is held by someone else or Blocked (it waits for the author's answer); `bfc ready %s` lists the free ones.", p.ShortID, p.ShortID))
	}
	writeImplementTask(&b, p.ShortID, t, why)
	fmt.Fprintf(&b, "\n### Commands for %s\n\n", t.ID)
	fmt.Fprintf(&b, "- Claim it: `bfc claim %s %s --json`\n", p.ShortID, t.ID)
	fmt.Fprintf(&b, "- Hand it off: `bfc handoff %s %s --done -m <note>` when it is finished, without `--done` when it is not; then `bfc push`\n", p.ShortID, t.ID)
	fmt.Fprintf(&b, "- Ask the author: `bfc ask %s --to %s --ref plan.md#AC-n -m <question>`\n", p.ShortID, authorAddress(p))
	b.WriteString("\n### Acceptance criteria\n\n")
	criteria := core.Criteria(p.Plan)
	if len(criteria) == 0 {
		b.WriteString("plan.md has no well-formed acceptance criteria.\n")
	}
	for _, c := range criteria {
		fmt.Fprintf(&b, "- %s: %s\n", c.ID, strings.ReplaceAll(c.Text, "\n", "\n  "))
	}
	b.WriteString("\n### plan.md\n\n")
	_, err := io.WriteString(w, fitDoc(b.String(), p.Plan, taskHandoffs(v, t.ID), "plan.md", p.ShortID))
	return err
}

// doneNote is what bfc prime implement says once every Task is completed:
// whether the Change review runs before the pull request depends on the
// rigor (issue #232).
func doneNote(short string, level core.Rigor) string {
	switch level {
	case core.RigorQuick:
		return fmt.Sprintf("Every Task of %s is completed. Its rigor is quick, so run no Change review: follow \"After the last Task\" in the skill above, then tell the user and offer the pull request.", short)
	case core.RigorCareful:
		return fmt.Sprintf("Every Task of %s is completed. Its rigor is careful, so a passing Change review is required: run `bfc review %s --no-fix` with a long timeout, fix blocking findings and rerun until `bfc show %s` lists a pass at the head, and open no pull request before. When it cannot run, stop and tell the user why. Then follow \"After the last Task\" in the skill above.", short, short, short)
	}
	return fmt.Sprintf("Every Task of %s is completed. Follow \"After the last Task\" in the skill above: run `bfc review %s --no-fix` with a long timeout before the pull request, then tell the user and offer it.", short, short)
}

// skillForRigor returns the implement-task skill with its "## Rigor"
// section reduced to the subsection of level, headed "Rigor",
// so that the levels not in force cost the agent no room. A skill without
// that section, such as an older copy of a repository's own, is returned
// whole.
func skillForRigor(skill string, level core.Rigor) string {
	const head = "\n## Rigor\n"
	i := strings.Index(skill, head)
	if i < 0 {
		return skill
	}
	start := i + len(head)
	end := len(skill)
	if j := strings.Index(skill[start:], "\n## "); j >= 0 {
		end = start + j
	}
	_, rest, ok := strings.Cut(skill[start:end], "\n### "+string(level)+"\n")
	if !ok {
		return skill
	}
	if next := strings.Index(rest, "\n### "); next >= 0 {
		rest = rest[:next]
	}
	return skill[:i] + "\n## Rigor: " + string(level) + "\n" + strings.TrimRight(rest, "\n") + "\n" + skill[end:]
}

// autoCheckNote asks, under check.run: auto, for the plan check of the
// pull request once it is open (plan bfc-0q9e): bfc check run starts it in
// a new session, and the agent that did the work does not check it.
func autoCheckNote(short string) string {
	return "This repository checks pull requests against their plan on its own (`check.run: auto`). " +
		"Once the pull request is open, run `bfc check run " + short + " --json` with a Bash timeout of at least 10 minutes (`timeout: 600000`): " +
		"it waits for the plan check, which runs in a new session and stores its result. " +
		"Report its result to the person, and do not check the pull request yourself."
}

// writeImplementTask writes the chosen Task: its text, state, holder and
// why it was chosen.
func writeImplementTask(b *strings.Builder, short string, t core.TaskView, why string) {
	fmt.Fprintf(b, "\n## Task %s\n\n", t.ID)
	fmt.Fprintf(b, "- Chosen because %s.\n", why)
	switch t.State {
	case core.TaskOpen:
		b.WriteString("- State: open\n")
	case core.TaskClaimed:
		fmt.Fprintf(b, "- State: claimed by %s\n", t.Holder.Email)
	default:
		fmt.Fprintf(b, "- State: %s, last held by %s\n", t.State, t.Holder.Email)
	}
	if t.State == core.TaskCompleted {
		fmt.Fprintf(b, "- It is completed; `bfc ready %s` lists the free Tasks.\n", short)
	}
	b.WriteString("\n" + t.Text + "\n")
}

// taskHandoffs returns the section with every Handoff of task in full,
// oldest first.
func taskHandoffs(v implementView, task string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "\n### Handoffs of %s\n\n", task)
	if v.Unread != "" {
		b.WriteString("The Handoffs cannot be read: " + v.Unread + "\n")
	}
	n := 0
	for _, h := range v.Handoffs {
		if h.Task != task {
			continue
		}
		n++
		what := "released"
		if h.Done {
			what = "completed"
		}
		fmt.Fprintf(&b, "#### Handoff %s, %s by %s <%s>, %s\n\n", h.ID, what, orDash(h.Author.Name), orDash(h.Author.Email), h.At.UTC().Format("2006-01-02 15:04"))
		b.WriteString(strings.TrimRight(h.Note, "\n") + "\n\n")
	}
	if n == 0 {
		b.WriteString("None yet: the Task starts from plan.md.\n")
	}
	var own []core.Handoff
	for _, h := range v.Handoffs {
		if h.Task == task {
			own = append(own, h)
		}
	}
	if qs := core.TaskQuestions(task, own, v.Messages); len(qs) > 0 {
		fmt.Fprintf(&b, "### Questions of %s\n\nThe Handoffs name these Questions to the plan author. Follow an answer; do not ask the same Question again.\n\n", task)
		for _, q := range qs {
			fmt.Fprintf(&b, "- Question %s: %s\n", q.Question.ID, strings.ReplaceAll(strings.TrimSpace(q.Question.Body), "\n", "\n  "))
			if q.Answered {
				fmt.Fprintf(&b, "  Answer from %s: %s\n", orDash(q.Answer.Author.Email), strings.ReplaceAll(strings.TrimSpace(q.Answer.Body), "\n", "\n  "))
			} else {
				b.WriteString("  Not answered yet: the Task is Blocked until the author answers.\n")
			}
		}
	}
	return b.String()
}
