package core

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/oklog/ulid/v2"
)

// PhaseName names what goes on with a plan that is approved or in progress,
// or what it waits for (issue #294).
type PhaseName string

// The names of a Plan phase, in the order PhaseOf tries them.
const (
	PhaseAsking        PhaseName = "asking"
	PhaseFindings      PhaseName = "findings"
	PhaseMerged        PhaseName = "merged"
	PhaseWorking       PhaseName = "working"
	PhaseReviewing     PhaseName = "reviewing"
	PhaseQueued        PhaseName = "queued"
	PhaseReviewBlocked PhaseName = "review-blocked"
	PhaseMerge         PhaseName = "merge"
	PhaseStopped       PhaseName = "stopped"
	PhaseStuck         PhaseName = "stuck"
	PhaseNoPullRequest PhaseName = "no-pull-request"
	PhaseReady         PhaseName = "ready"
)

// Phase is the Plan phase of a plan: derived from what the clone knows and
// never stored.
type Phase struct {
	Name PhaseName
	// Message says in one line what goes on or what the plan waits for.
	Message string
	// WaitsOn are the people the plan waits for, none while something works.
	WaitsOn []Person
	// Command takes the plan on, "" when no command does.
	Command string
}

// The steps of the runner after the last Task of a plan, as it writes them
// into its state.
const (
	StepChangeReview = "change-review"
	StepPullRequest  = "pull-request"
)

// The states of the runner in RunnerView.State that a phase depends on.
const (
	RunnerRunning = "running"
	RunnerStopped = "stopped"
	RunnerFailed  = "failed"
	RunnerIdle    = "idle"
)

// RunnerView is what the runner of this clone (ADR 0037) says of one plan.
// The zero RunnerView is a clone whose runner never had the plan.
type RunnerView struct {
	// Alive says whether a runner holds the lock of the clone, and Started
	// since when.
	Alive   bool
	Started time.Time
	// Queued says whether the plan is in the runner's queue.
	Queued bool
	// State, Step, Message and At are what a runner wrote about the plan
	// last. State is "" when none did; Step is "" before the last Task is
	// merged, and in what an older bfc wrote.
	State, Step, Message string
	At                   time.Time
	// Claims are the Tasks whose Claim the runner made.
	Claims map[string]bool
	// Stopped are the Tasks of Claims whose Crewmate was stopped, each with
	// who stopped it: nothing takes them up until someone steers it.
	Stopped map[string]string
	// AtLimit are those of Stopped that used up their cost limit, each with
	// what it cost, such as "$5.02 of $5.00": only the developer allows more.
	AtLimit map[string]string
	// Stuck are the Tasks of Claims whose Crewmate cannot go on and waits for
	// the First mate, each with the first line of its report.
	Stuck map[string]string
	// Waiting are the Tasks whose Crewmate is Queued, and the steps after the
	// last Task that wait for room or at the limit. A Task that has not begun
	// has no Claim.
	Waiting map[string]CrewWait
}

// CrewWait says why a Crewmate is Queued.
type CrewWait struct {
	// Reason is WaitsRoom or WaitsLimit.
	Reason string
	Since  time.Time
	// Reset is when the limit resets, nil for room and when it is not known.
	Reset *time.Time
	// Auto says that it goes on by itself after the limit.
	Auto bool
	// What says it in words, after "waits", such as "for room".
	What string
}

// The reasons of a Queued Crewmate.
const (
	WaitsRoom  = "room"  // the computer has no room for one more
	WaitsLimit = "limit" // the limit of the subscription is used up
)

// Works reports whether the runner that is alive works on the plan now. A
// plan that a runner which died left as running is older than the lock of
// the runner after it.
func (r RunnerView) Works() bool {
	return r.Alive && r.State == RunnerRunning && !r.At.Before(r.Started)
}

// PhaseInput is what PhaseOf needs to know of a plan.
type PhaseInput struct {
	Status Status
	Plan   []byte // plan.md
	// Since has the time of the Event that gave each Task its state
	// (TaskSince).
	Since    map[string]time.Time
	Handoffs []Handoff
	Messages []Message
	Checks   []PullRequestCheck
	Reviews  []ChangeReview
	// PullRequests are those of the plan. PullRequestsUnread says why they
	// are not known, "" when they were read.
	PullRequests       []PullRequest
	PullRequestsUnread string
	Runner             RunnerView
}

// TaskSince returns, for each Task with a valid Claim, the time of the
// valid Event that gave it its state.
func TaskSince(plan ulid.ULID, events []Event, planBlob string) map[string]time.Time {
	skipped := SkippedEvents(plan, events, planBlob)
	out := map[string]time.Time{}
	for _, e := range events {
		switch e.Type {
		case Claimed, Released, Completed:
			if !slices.Contains(skipped, e.ID) {
				out[e.Task] = e.At
			}
		}
	}
	return out
}

// PhaseOf returns the Plan phase of a plan. ok is false for a plan that is
// neither approved nor in progress. The order of the cases is the rule: a
// decision a person owes comes before work that goes on beside it.
func PhaseOf(in PhaseInput) (p Phase, ok bool) {
	st, run := in.Status, in.Runner
	if !HasWork(st.State) {
		return Phase{}, false
	}
	author := []Person{st.Author}
	start, resume := "bfc run "+st.ShortID+" --background", "bfc crew resume"
	queued := func(line string, byHand bool) Phase {
		if byHand {
			return Phase{Name: PhaseQueued, Message: line, WaitsOn: author, Command: resume}
		}
		return Phase{Name: PhaseQueued, Message: line}
	}
	tasks := TaskViews(st, in.Plan)
	completed := len(tasks) > 0 && !slices.ContainsFunc(tasks, func(t TaskView) bool { return t.State != TaskCompleted })
	merges := MergeState(in.PullRequests)

	if asks := askingLine(tasks, BlockedTasks(st, in.Handoffs, in.Messages)); asks != "" {
		return Phase{Name: PhaseAsking, Message: asks, WaitsOn: author}, true
	}
	if found := findingsLine(in.Checks); found != "" {
		return Phase{Name: PhaseFindings, Message: found, WaitsOn: author}, true
	}
	if merges.AllMerged {
		msg := fmt.Sprintf("%s merged; the plan can be marked done.", pullRequestsAre(merges.Merged))
		return Phase{Name: PhaseMerged, Message: msg, WaitsOn: author, Command: "bfc done " + st.ShortID}, true
	}
	held, others := holdersLine(tasks, run)
	if others || run.Works() && !completed {
		msg := "The runner works on the plan."
		if held != "" {
			msg = "In progress: " + held + "."
		}
		if line, _, byHand := queuedLine(tasks, run); held == "" && line != "" {
			return queued(line, byHand), true
		} else if line != "" {
			msg += " " + line
		}
		return Phase{Name: PhaseWorking, Message: msg}, true
	}
	if line, atLimit, byHand := queuedLine(tasks, run); atLimit || run.waits(StepChangeReview) || run.waits(StepPullRequest) {
		return queued(line, byHand), true
	}
	if run.Works() {
		return Phase{Name: PhaseReviewing, Message: reviewingLine(run.Step, in)}, true
	}
	if run.Alive && run.Queued {
		return Phase{Name: PhaseQueued, Message: "In the queue: the runner takes the plan up next."}, true
	}
	if stopped, stuck := onlyWaiting(st, tasks, run); len(stopped)+len(stuck) > 0 {
		first, command := append(stopped, stuck...)[0], "bfc crew steer "
		if run.AtLimit[first] != "" {
			command = "bfc crew allow "
		}
		p := Phase{Name: PhaseStuck, Message: waitingLine(stopped, stuck, run), Command: command + st.ShortID + "/" + first}
		if len(stopped) > 0 {
			p.Name, p.WaitsOn = PhaseStopped, author
		}
		return p, true
	}
	if r, ok := newestReview(in.Reviews); ok && len(r.Blocking()) > 0 {
		n := len(r.Blocking())
		msg := fmt.Sprintf("Round %d of the Change review has %s.", r.Round, plural(n, "blocking Review finding", "blocking Review findings"))
		return Phase{Name: PhaseReviewBlocked, Message: msg, WaitsOn: author, Command: "bfc review " + st.ShortID}, true
	}
	if pr := openPullRequest(in.PullRequests); completed && pr > 0 {
		return Phase{Name: PhaseMerge, Message: fmt.Sprintf("Pull request #%d is open and waits for its merge.", pr), WaitsOn: author}, true
	}
	if why := stoppedLine(in, tasks, completed); why != "" {
		return Phase{Name: PhaseStopped, Message: why, WaitsOn: author, Command: start}, true
	}
	if completed && in.PullRequestsUnread != "" {
		msg := "Every Task is completed, but the pull request could not be read: " + firstLineOf(in.PullRequestsUnread)
		return Phase{Name: PhaseMerge, Message: msg, WaitsOn: author}, true
	}
	idle := ""
	if run.State == RunnerIdle && in.runnerMessageHolds() && firstLineOf(run.Message) != "" {
		idle = " " + firstLineOf(run.Message)
	}
	switch {
	case completed:
		return Phase{Name: PhaseNoPullRequest, Message: "Every Task is completed, but no pull request is open or merged." + idle, WaitsOn: author, Command: start}, true
	case len(tasks) == 0:
		// Nothing to run: no command takes it on.
		return Phase{Name: PhaseReady, Message: "plan.md has no Tasks." + idle, WaitsOn: author}, true
	}
	open := 0
	for _, t := range tasks {
		if t.State == TaskOpen {
			open++
		}
	}
	msg := fmt.Sprintf("Nothing works on the plan; open Tasks: %d of %d.", open, len(tasks))
	return Phase{Name: PhaseReady, Message: msg + idle, WaitsOn: author, Command: start}, true
}

// runnerMessageHolds reports whether what the runner wrote last still
// describes the plan: no Event of a Task is newer.
func (in PhaseInput) runnerMessageHolds() bool {
	for _, at := range in.Since {
		if at.After(in.Runner.At) {
			return false
		}
	}
	return true
}

// askingLine names each Blocked Task with the first line of the Question it
// waits for, "" when none is Blocked.
func askingLine(tasks []TaskView, blocked map[string][]Message) string {
	var asks []string
	for _, t := range tasks {
		if qs := blocked[t.ID]; len(qs) > 0 {
			asks = append(asks, fmt.Sprintf("%s asks: “%s”", t.ID, firstLineOf(qs[0].Body)))
		}
	}
	return strings.Join(asks, "; ")
}

// findingsLine names each pull request whose newest check has Findings that
// are not acknowledged, with their number.
func findingsLine(checks []PullRequestCheck) string {
	var found []string
	for _, c := range checks {
		n := 0
		for _, f := range c.Findings {
			if !f.Acknowledged {
				n++
			}
		}
		if n > 0 {
			found = append(found, fmt.Sprintf("pull request #%d has %s", c.Check.PR, plural(n, "Finding", "Findings")))
		}
	}
	if len(found) == 0 {
		return ""
	}
	return "The plan check of " + strings.Join(found, ", of ") + " to look at."
}

// onlyWaiting returns the Tasks whose Crewmate is stopped and those whose
// Crewmate is stuck, when no other Task can go on without them; else none.
func onlyWaiting(st Status, tasks []TaskView, run RunnerView) (stopped, stuck []string) {
	for _, t := range tasks {
		switch {
		case run.Stopped[t.ID] != "":
			stopped = append(stopped, t.ID)
		case run.isStuck(t.ID):
			stuck = append(stuck, t.ID)
		case t.State == TaskClaimed, t.State != TaskCompleted && DependenciesCompleted(st, t.Task):
			return nil, nil
		}
	}
	return stopped, stuck
}

func (r RunnerView) isStuck(task string) bool {
	_, ok := r.Stuck[task]
	return ok
}

// waitingLine says why each Crewmate of onlyWaiting does not go on.
func waitingLine(stopped, stuck []string, run RunnerView) string {
	var out []string
	steered := len(stuck) > 0
	for _, id := range stopped {
		if cost := run.AtLimit[id]; cost != "" {
			out = append(out, id+" reached its cost limit ("+cost+")")
			continue
		}
		out = append(out, id+" was stopped by "+run.Stopped[id])
		steered = true
	}
	for _, id := range stuck {
		out = append(out, fmt.Sprintf("%s is stuck and waits for the First mate: “%s”", id, run.Stuck[id]))
	}
	line := strings.Join(out, ", ")
	if !steered {
		return line + "; bfc crew allow lets it go on."
	}
	return line + "; words to the crewmate start it again."
}

// holdersLine names the claimed Tasks that someone works on with their
// holders. others says that someone other than the runner of this clone holds
// one.
func holdersLine(tasks []TaskView, run RunnerView) (line string, others bool) {
	var held []string
	for _, t := range tasks {
		if t.State != TaskClaimed || run.Stopped[t.ID] != "" || run.isStuck(t.ID) || run.waits(t.ID) {
			continue
		}
		who := personName(t.Holder)
		if t.Agent != "" {
			who += " with " + t.Agent
		}
		held = append(held, t.ID+" by "+who)
		others = others || !run.Claims[t.ID]
	}
	return strings.Join(held, ", "), others
}

// queuedLine names the Tasks whose Crewmate is Queued, and the step that waits,
// each with what it waits for; "" when none is. atLimit says that one of them
// waits at the limit of the subscription, byHand that a person has to resume it.
func queuedLine(tasks []TaskView, run RunnerView) (line string, atLimit, byHand bool) {
	names := map[string][]string{} // by what they wait for
	var whats []string
	add := func(id, name string) {
		w, ok := run.Waiting[id]
		if !ok {
			return
		}
		if names[w.What] == nil {
			whats = append(whats, w.What)
		}
		names[w.What] = append(names[w.What], name)
		atLimit = atLimit || w.Reason == WaitsLimit
		byHand = byHand || w.Reason == WaitsLimit && !w.Auto
	}
	for _, t := range tasks {
		add(t.ID, t.ID)
	}
	add(StepChangeReview, "The Change review")
	add(StepPullRequest, "The pull request")
	var out []string
	for _, what := range whats {
		wait := " waits "
		if len(names[what]) > 1 {
			wait = " wait "
		}
		out = append(out, strings.Join(names[what], ", ")+wait+what+".")
	}
	return strings.Join(out, " "), atLimit, byHand
}

func (r RunnerView) waits(task string) bool {
	_, ok := r.Waiting[task]
	return ok
}

func personName(p Person) string {
	if p.Name != "" {
		return p.Name
	}
	return p.Email
}

// reviewingLine says which step after the last Task the runner is at. An
// older bfc wrote no step.
func reviewingLine(step string, in PhaseInput) string {
	switch step {
	case StepChangeReview:
		return fmt.Sprintf("Round %d of the Change review is under way.", NextReviewRound(in.Reviews))
	case StepPullRequest:
		if pr := openPullRequest(in.PullRequests); pr > 0 {
			return fmt.Sprintf("Pull request #%d is open; the runner finishes its run.", pr)
		}
		return "The runner opens the pull request."
	}
	return "Every Task is completed; the runner finishes the plan."
}

// stoppedLine says why nothing goes on although a run or a Task began, ""
// when neither did: the run was interrupted, the runner stopped or failed, or
// a Task is Paused.
func stoppedLine(in PhaseInput, tasks []TaskView, completed bool) string {
	run := in.Runner
	// The runner died: it still says running, or its Claim is still held.
	interrupted := "The run was interrupted before it finished the plan."
	// The Events of its own Tasks are newer than running, so they say nothing;
	// but once every Task was completed after it, the run is over.
	if run.State == RunnerRunning && (!completed || in.runnerMessageHolds()) {
		return interrupted
	}
	if (run.State == RunnerStopped || run.State == RunnerFailed) && in.runnerMessageHolds() {
		if msg := firstLineOf(run.Message); msg != "" {
			return msg
		}
		return "The run " + run.State + "."
	}
	var paused []string
	for _, t := range tasks {
		switch t.State {
		case TaskClaimed:
			return interrupted // everyone else's Claims are working
		case TaskPaused:
			line := t.ID + " is Paused"
			if note := handoffSummary(in.Handoffs, t.Handoff); note != "" {
				line += ": " + note
			}
			paused = append(paused, line)
		}
	}
	return strings.Join(paused, "; ")
}

func newestReview(rs []ChangeReview) (ChangeReview, bool) {
	if len(rs) == 0 {
		return ChangeReview{}, false
	}
	return slices.MaxFunc(rs, func(a, b ChangeReview) int { return a.ID.Compare(b.ID) }), true
}

// openPullRequest returns the number of the newest open pull request, 0
// when none is open.
func openPullRequest(prs []PullRequest) int {
	n := 0
	for _, p := range prs {
		if p.State == PullRequestOpen {
			n = max(n, p.Number)
		}
	}
	return n
}

// pullRequestsAre is "Pull request #12 is" or "Pull requests #12, #14 are".
func pullRequestsAre(prs []int) string {
	names := make([]string, len(prs))
	for i, n := range prs {
		names[i] = fmt.Sprintf("#%d", n)
	}
	if len(prs) == 1 {
		return "Pull request " + names[0] + " is"
	}
	return "Pull requests " + strings.Join(names, ", ") + " are"
}

// StepState is the state of a step after the last Task of a plan.
type StepState string

// The states of a step. A Change review is working, passed or blocked, a
// pull request working, open or merged.
const (
	StepWorking StepState = "working"
	StepPassed  StepState = "passed"
	StepBlocked StepState = "blocked"
	StepOpen    StepState = "open"
	StepMerged  StepState = "merged"
)

// PlanStep is work of a plan after its last Task: its Change review or its
// pull request. It is not a Task and is not counted as one.
type PlanStep struct {
	Name  string // StepChangeReview or StepPullRequest
	State StepState
	// Round and Verdict are those of the newest Change review. While one
	// runs, Round is the one that runs and Verdict is "".
	Round   int
	Verdict string
	// Number is that of the pull request, 0 while it is not known.
	Number int
}

// StepsOf returns the steps of a plan that have begun, in their order.
func StepsOf(in PhaseInput) []PlanStep {
	var out []PlanStep
	working := func(step string) bool {
		return in.Runner.Works() && in.Runner.Step == step && !in.Runner.waits(step)
	}
	if working(StepChangeReview) {
		out = append(out, PlanStep{Name: StepChangeReview, State: StepWorking, Round: NextReviewRound(in.Reviews)})
	} else if r, ok := newestReview(in.Reviews); ok {
		s := PlanStep{Name: StepChangeReview, State: StepBlocked, Round: r.Round, Verdict: r.Verdict}
		if r.Verdict == VerdictPass {
			s.State = StepPassed
		}
		out = append(out, s)
	}
	pr := PlanStep{Name: StepPullRequest, Number: openPullRequest(in.PullRequests)}
	merged := MergeState(in.PullRequests).Merged
	switch {
	case working(StepPullRequest):
		pr.State = StepWorking
	case pr.Number > 0:
		pr.State = StepOpen
	case len(merged) > 0:
		pr.State, pr.Number = StepMerged, merged[len(merged)-1]
	default:
		return out
	}
	return append(out, pr)
}
