package core

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/oklog/ulid/v2"
)

var (
	phaseAda = Person{Name: "Ada", Email: "ada@example.com"}
	phaseBen = Person{Name: "Ben", Email: "ben@example.com"}
	phaseAt  = time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC)

	phaseQuestion = ulid.MustParse("01JEKQ0000000000000000AAAA")
	phaseHandoff  = ulid.MustParse("01JEKR0000000000000000CCCC")
)

const phasePlan = "## Tasks\n\n- T-1: Add the client.\n- T-2: Wire the flag.\n"

// phaseBase is an in-progress plan by Ada whose Tasks have the given states,
// each changed at phaseAt and claimed by Ben with claude-code.
func phaseBase(states ...TaskState) PhaseInput {
	in := PhaseInput{
		Status: Status{State: StateInProgress, ShortID: "bfc-1234", Author: phaseAda, Tasks: map[string]TaskStatus{}},
		Plan:   []byte(phasePlan),
		Since:  map[string]time.Time{},
		Runner: RunnerView{Claims: map[string]bool{}},
	}
	for i, st := range states {
		if st == TaskOpen {
			continue
		}
		id := []string{"T-1", "T-2"}[i]
		ts := TaskStatus{State: st, Claim: Claim{Holder: phaseBen, Agent: "claude-code"}}
		if st == TaskPaused {
			ts.Handoff = phaseHandoff.String()
			in.Handoffs = append(in.Handoffs, Handoff{ID: phaseHandoff, Author: phaseBen, Task: id, Note: "The tests fail.\n\nMore."})
		}
		in.Status.Tasks[id], in.Since[id] = ts, phaseAt
	}
	return in
}

type phaseEdit func(*PhaseInput)

func phaseWith(in PhaseInput, edits ...phaseEdit) PhaseInput {
	for _, e := range edits {
		e(&in)
	}
	return in
}

// The facts the rows of the table in plan.md of bfc-2rt2 are made of.
func asksQuestion(in *PhaseInput) {
	in.Messages = append(in.Messages, Message{ID: phaseQuestion, Author: phaseBen, Agent: "claude-code", To: []string{phaseAda.Email}, Body: "Which format?\nJSON or YAML."})
	in.Handoffs = []Handoff{{ID: phaseHandoff, Author: phaseBen, Agent: "claude-code", Task: "T-1", Note: "Asked " + phaseQuestion.String()}}
}

func hasFindings(in *PhaseInput) {
	in.Checks = append(in.Checks, PullRequestCheck{Check: Check{PR: 12}, Findings: []Finding{{PR: 12, Criterion: "AC-1"}, {PR: 12, OutOfScope: "x"}}})
}

func pullRequest(n int, st PullRequestState) phaseEdit {
	return func(in *PhaseInput) { in.PullRequests = append(in.PullRequests, PullRequest{Number: n, State: st}) }
}

func unread(in *PhaseInput) { in.PullRequestsUnread = "gh is not logged in to GitHub" }

func reviewed(round int, verdict string) phaseEdit {
	return func(in *PhaseInput) {
		r := ChangeReview{ID: ulid.MustNew(uint64(round), nil), Round: round, Verdict: verdict}
		if verdict == VerdictBlocking {
			r.Findings = []ReviewFinding{{Severity: ReviewBlocking, Text: "wrong"}, {Severity: ReviewAdvice, Text: "name"}}
		}
		in.Reviews = append(in.Reviews, r)
	}
}

// ran is what the runner wrote last, after the newest Event of a Task.
func ran(state, message string) phaseEdit {
	return func(in *PhaseInput) {
		in.Runner.State, in.Runner.Message, in.Runner.At = state, message, phaseAt.Add(time.Minute)
	}
}

// alive is a runner that took the lock before ran and after phaseAt.
func alive(in *PhaseInput) {
	in.Runner.Alive, in.Runner.Started = true, phaseAt.Add(30*time.Second)
}
func inQueue(in *PhaseInput) { in.Runner.Queued = true }
func atStep(step string) phaseEdit {
	return func(in *PhaseInput) { in.Runner.Step = step }
}
func runnerClaims(task string) phaseEdit {
	return func(in *PhaseInput) { in.Runner.Claims[task] = true }
}

// crewmateStuck says that the crewmate of the Task waits for the First mate.
func crewmateStuck(task string) phaseEdit {
	return func(in *PhaseInput) {
		in.Runner.Claims[task] = true
		in.Runner.Stuck = map[string]string{task: "Which client?"}
	}
}

func crewmateStopped(task string) phaseEdit {
	return func(in *PhaseInput) {
		in.Runner.Claims[task] = true
		in.Runner.Stopped = map[string]string{task: "the developer"}
	}
}

// crewmateAtLimit is the Crewmate of the runner's Claim on the Task, which used
// up its cost limit.
func crewmateAtLimit(task string) phaseEdit {
	return func(in *PhaseInput) {
		crewmateStopped(task)(in)
		in.Runner.AtLimit = map[string]string{task: "$5.02 of $5.00"}
	}
}

// crewmateQueued is a Task whose Crewmate waits for room.
func crewmateQueued(task string) phaseEdit {
	return func(in *PhaseInput) {
		if in.Runner.Waiting == nil {
			in.Runner.Waiting = map[string]CrewWait{}
		}
		in.Runner.Waiting[task] = CrewWait{Reason: WaitsRoom, Since: phaseAt, What: "for room on this computer"}
	}
}

// waitsAtLimit is a Task, or a step of the runner, that waits at the limit of
// the subscription.
func waitsAtLimit(id string) phaseEdit {
	return func(in *PhaseInput) {
		if in.Runner.Waiting == nil {
			in.Runner.Waiting = map[string]CrewWait{}
		}
		in.Runner.Waiting[id] = CrewWait{Reason: WaitsLimit, Since: phaseAt, What: "at the limit"}
	}
}

// goesOnByItself turns auto resume on for all that waits at the limit.
func goesOnByItself(in *PhaseInput) {
	for id, w := range in.Runner.Waiting {
		w.Auto = true
		in.Runner.Waiting[id] = w
	}
}

// independent makes T-2 a Task that does not wait for T-1.
func independent(in *PhaseInput) {
	in.Plan = []byte("## Tasks\n\n- T-1: Add the client.\n- T-2: Wire the flag.\n  after: none\n")
}

// taskEventAfterTheRun is a Task changed after the runner wrote its state.
func taskEventAfterTheRun(in *PhaseInput) { in.Since["T-1"] = phaseAt.Add(time.Hour) }

// AC-1, AC-3 to AC-6: the phase of each row, the order of the rows and each
// detail of plan.md.
func TestPhaseOf(t *testing.T) {
	t.Parallel()
	const run, resume = "bfc run bfc-1234 --background", "bfc crew resume"
	open, claimed, paused, done := TaskOpen, TaskClaimed, TaskPaused, TaskCompleted
	cases := []struct {
		name    string
		in      PhaseInput
		want    PhaseName
		command string
		says    []string
		not     string // what the message must not say
	}{
		// Every row.
		{"asking", phaseWith(phaseBase(paused, open), asksQuestion), PhaseAsking, "", []string{"T-1", "“Which format?”"}, "YAML"},
		{"findings", phaseWith(phaseBase(done, done), hasFindings), PhaseFindings, "", []string{"#12", "2 Findings"}, ""},
		{"merged", phaseWith(phaseBase(done, done), pullRequest(12, PullRequestMerged)), PhaseMerged, "bfc done bfc-1234", []string{"#12"}, ""},
		{"working: the runner", phaseWith(phaseBase(claimed, open), alive, ran(RunnerRunning, ""), runnerClaims("T-1")), PhaseWorking, "", []string{"T-1", "Ben", "claude-code"}, ""},
		{"working: the runner between Tasks", phaseWith(phaseBase(done, open), alive, ran(RunnerRunning, "")), PhaseWorking, "", []string{"runner"}, ""},
		{"working: someone else", phaseBase(claimed, open), PhaseWorking, "", []string{"T-1", "Ben"}, ""},
		{"reviewing: the Change review", phaseWith(phaseBase(done, done), alive, ran(RunnerRunning, ""), atStep(StepChangeReview), reviewed(1, VerdictBlocking)), PhaseReviewing, "", []string{"Round 2", "Change review"}, "pull request"},
		{"reviewing: the pull request", phaseWith(phaseBase(done, done), alive, ran(RunnerRunning, ""), atStep(StepPullRequest)), PhaseReviewing, "", []string{"pull request"}, "Change review"},
		{"queued", phaseWith(phaseBase(open, open), alive, inQueue), PhaseQueued, "", []string{"next"}, ""},
		{"review-blocked", phaseWith(phaseBase(done, done), reviewed(1, VerdictPass), reviewed(4, VerdictBlocking)), PhaseReviewBlocked, "bfc review bfc-1234", []string{"Round 4", "1 blocking"}, ""},
		{"merge", phaseWith(phaseBase(done, done), pullRequest(12, PullRequestOpen)), PhaseMerge, "", []string{"#12"}, ""},
		{"stopped: the runner stopped", phaseWith(phaseBase(open, open), ran(RunnerStopped, "bfc-1234 was stopped with bfc run stop.")), PhaseStopped, run, []string{"was stopped with bfc run stop."}, ""},
		{"stopped: the runner failed", phaseWith(phaseBase(paused, open), ran(RunnerFailed, "T-1 failed: boom.\nIts log.")), PhaseStopped, run, []string{"T-1 failed: boom."}, "Its log"},
		{"stopped: a Paused Task", phaseBase(paused, open), PhaseStopped, run, []string{"T-1 is Paused", "The tests fail."}, "More"},
		{"no-pull-request", phaseBase(done, done), PhaseNoPullRequest, run, []string{"no pull request"}, ""},
		{"ready", phaseBase(open, open), PhaseReady, run, []string{"2 of 2"}, ""},
		// Plan bfc-nkp3 AC-12: a stopped Crewmate waits for its author.
		{"stopped: a crewmate", phaseWith(phaseBase(claimed, open), crewmateStopped("T-1"), ran(RunnerStopped, "x")), PhaseStopped, "bfc crew steer bfc-1234/T-1", []string{"T-1 was stopped by the developer"}, "interrupted"},
		{"working: a crewmate is stopped, another works", phaseWith(phaseBase(claimed, claimed), independent, alive, ran(RunnerRunning, ""), crewmateStopped("T-1"), runnerClaims("T-2")), PhaseWorking, "", []string{"T-2"}, "T-1"},
		// Plan bfc-8dfc AC-4: a Crewmate that is Queued waits for room.
		{"queued: every crewmate waits for room", phaseWith(phaseBase(open, open), independent, alive, ran(RunnerRunning, ""), crewmateQueued("T-1"), crewmateQueued("T-2")), PhaseQueued, "", []string{"T-1, T-2 wait for room on this computer."}, "progress"},
		{"queued: a crewmate that goes on waits for room", phaseWith(phaseBase(claimed, open), alive, ran(RunnerRunning, ""), runnerClaims("T-1"), crewmateQueued("T-1")), PhaseQueued, "", []string{"T-1 waits for room"}, "Ben"},
		{"working: one works, another waits for room", phaseWith(phaseBase(claimed, open), independent, alive, ran(RunnerRunning, ""), runnerClaims("T-1"), crewmateQueued("T-2")), PhaseWorking, "", []string{"In progress: T-1 by Ben with claude-code. T-2 waits for room"}, ""},
		// Plan bfc-8dfc AC-10: work at the limit waits for its author to resume it,
		// also once the runner has ended.
		{"queued: a crewmate at the limit", phaseWith(phaseBase(claimed, open), ran("limit", "x"), waitsAtLimit("T-1")), PhaseQueued, resume, []string{"T-1 waits at the limit."}, "Ben"},
		{"queued: one at the limit, one for room", phaseWith(phaseBase(open, open), independent, alive, ran(RunnerRunning, ""), waitsAtLimit("T-2"), crewmateQueued("T-1")), PhaseQueued, resume, []string{"T-1 waits for room on this computer. T-2 waits at the limit."}, ""},
		{"working: one works, another waits at the limit", phaseWith(phaseBase(claimed, open), independent, alive, ran(RunnerRunning, ""), runnerClaims("T-1"), waitsAtLimit("T-2")), PhaseWorking, "", []string{"T-1 by Ben", "T-2 waits at the limit."}, ""},
		{"queued: the Change review at the limit", phaseWith(phaseBase(done, done), ran("limit", "x"), atStep(StepChangeReview), waitsAtLimit(StepChangeReview)), PhaseQueued, resume, []string{"The Change review waits at the limit."}, "no pull request"},
		{"queued: the pull request at the limit", phaseWith(phaseBase(done, done), alive, ran(RunnerRunning, ""), atStep(StepPullRequest), waitsAtLimit(StepPullRequest)), PhaseQueued, resume, []string{"The pull request waits at the limit."}, ""},
		// Plan bfc-ayas AC-6: a step waits for room like a Crewmate.
		{"queued: the Change review waits for room", phaseWith(phaseBase(done, done), alive, ran(RunnerRunning, ""), atStep(StepChangeReview), crewmateQueued(StepChangeReview)), PhaseQueued, "", []string{"The Change review waits for room on this computer."}, "Round"},
		{"queued: the pull request waits for room", phaseWith(phaseBase(done, done), alive, ran(RunnerRunning, ""), atStep(StepPullRequest), crewmateQueued(StepPullRequest)), PhaseQueued, "", []string{"The pull request waits for room on this computer."}, "opens"},
		// AC-12, AC-15: with auto resume it waits for nobody.
		{"queued: a crewmate at the limit goes on by itself", phaseWith(phaseBase(claimed, open), alive, ran(RunnerRunning, ""), waitsAtLimit("T-1"), goesOnByItself), PhaseQueued, "", []string{"T-1 waits at the limit."}, "Ben"},
		{"queued: a step at the limit goes on by itself", phaseWith(phaseBase(done, done), alive, ran(RunnerRunning, ""), atStep(StepChangeReview), waitsAtLimit(StepChangeReview), goesOnByItself), PhaseQueued, "", []string{"The Change review waits at the limit."}, "Round"},
		// Plan bfc-1716 AC-11: one at its cost limit waits for more, not for words.
		{"stopped: a crewmate at its cost limit", phaseWith(phaseBase(claimed, open), crewmateAtLimit("T-1"), ran(RunnerStopped, "x")), PhaseStopped, "bfc crew allow bfc-1234/T-1", []string{"T-1 reached its cost limit ($5.02 of $5.00); bfc crew allow"}, "words"},
		{"stopped: one at its cost limit, one stuck", phaseWith(phaseBase(claimed, claimed), independent, crewmateAtLimit("T-2"), crewmateStuck("T-1")), PhaseStopped, "bfc crew allow bfc-1234/T-2", []string{"T-2 reached its cost limit", "T-1 is stuck", "words to the crewmate"}, ""},
		// Plan bfc-g5ya AC-14: a stuck one waits for the First mate, not for a person.
		{"stuck: a crewmate", phaseWith(phaseBase(claimed, open), crewmateStuck("T-1"), ran(RunnerStopped, "x")), PhaseStuck, "bfc crew steer bfc-1234/T-1", []string{"T-1 is stuck and waits for the First mate: “Which client?”"}, "interrupted"},
		{"working: a crewmate is stuck, another works", phaseWith(phaseBase(claimed, claimed), independent, alive, ran(RunnerRunning, ""), crewmateStuck("T-1"), runnerClaims("T-2")), PhaseWorking, "", []string{"T-2"}, "T-1"},
		{"stuck: a crewmate, and a Task that can run", phaseWith(phaseBase(claimed, open), independent, crewmateStuck("T-1"), ran(RunnerFailed, "boom")), PhaseStopped, run, []string{"boom"}, ""},
		{"stopped before stuck", phaseWith(phaseBase(claimed, claimed), independent, crewmateStopped("T-2"), crewmateStuck("T-1")), PhaseStopped, "bfc crew steer bfc-1234/T-2", []string{"T-2 was stopped by the developer", "T-1 is stuck"}, ""},
		{"stopped: a crewmate, and a Task that can run", phaseWith(phaseBase(claimed, open), independent, crewmateStopped("T-1"), ran(RunnerFailed, "boom")), PhaseStopped, run, []string{"boom"}, ""},

		// The order: each row wins from those below it.
		{"asking before everything", phaseWith(phaseBase(paused, claimed), asksQuestion, hasFindings, pullRequest(12, PullRequestMerged), alive, inQueue, ran(RunnerRunning, "")), PhaseAsking, "", nil, ""},
		{"findings before merged", phaseWith(phaseBase(done, done), hasFindings, pullRequest(12, PullRequestMerged)), PhaseFindings, "", nil, ""},
		{"findings before merge", phaseWith(phaseBase(done, done), hasFindings, pullRequest(12, PullRequestOpen)), PhaseFindings, "", nil, ""},
		{"merged before working", phaseWith(phaseBase(done, claimed), pullRequest(12, PullRequestMerged)), PhaseMerged, "bfc done bfc-1234", nil, ""},
		{"merged before reviewing", phaseWith(phaseBase(done, done), pullRequest(12, PullRequestMerged), alive, ran(RunnerRunning, "")), PhaseMerged, "bfc done bfc-1234", nil, ""},
		{"working before queued", phaseWith(phaseBase(claimed, open), alive, inQueue, ran(RunnerRunning, "")), PhaseWorking, "", nil, ""},
		{"working before stopped", phaseWith(phaseBase(paused, claimed), ran(RunnerFailed, "T-1 failed")), PhaseWorking, "", []string{"T-2"}, "failed"},
		{"reviewing before queued", phaseWith(phaseBase(done, done), alive, inQueue, ran(RunnerRunning, "")), PhaseReviewing, "", nil, ""},
		{"reviewing before review-blocked", phaseWith(phaseBase(done, done), alive, ran(RunnerRunning, ""), reviewed(1, VerdictBlocking)), PhaseReviewing, "", nil, ""},
		{"reviewing before merge", phaseWith(phaseBase(done, done), alive, ran(RunnerRunning, ""), atStep(StepPullRequest), pullRequest(12, PullRequestOpen)), PhaseReviewing, "", []string{"#12"}, ""},
		{"queued before review-blocked", phaseWith(phaseBase(done, done), alive, inQueue, reviewed(4, VerdictBlocking)), PhaseQueued, "", nil, ""},
		{"queued before stopped", phaseWith(phaseBase(paused, open), alive, inQueue, ran(RunnerFailed, "T-1 failed")), PhaseQueued, "", nil, ""},
		{"review-blocked before merge", phaseWith(phaseBase(done, done), reviewed(4, VerdictBlocking), pullRequest(12, PullRequestOpen)), PhaseReviewBlocked, "bfc review bfc-1234", nil, ""},
		{"merge before stopped", phaseWith(phaseBase(done, done), pullRequest(12, PullRequestOpen), ran(RunnerFailed, "pushing failed")), PhaseMerge, "", nil, "pushing"},
		{"stopped before no-pull-request", phaseWith(phaseBase(done, done), ran(RunnerFailed, "pushing failed")), PhaseStopped, run, []string{"pushing failed"}, ""},
		{"stopped before ready", phaseWith(phaseBase(paused, open)), PhaseStopped, run, nil, ""},

		// The runner's own message, and the ends that never stop a plan.
		{"an old failure, the Task completed since", phaseWith(phaseBase(done, open), ran(RunnerFailed, "T-1 failed"), taskEventAfterTheRun), PhaseReady, run, nil, "failed"},
		{"an old failure, every Task completed since", phaseWith(phaseBase(done, done), ran(RunnerFailed, "T-1 failed"), taskEventAfterTheRun), PhaseNoPullRequest, run, nil, "failed"},
		{"an old failure, a Task Paused since", phaseWith(phaseBase(paused, open), ran(RunnerFailed, "T-9 failed"), taskEventAfterTheRun), PhaseStopped, run, []string{"T-1 is Paused"}, "T-9"},
		{"finished does not stop a plan", phaseWith(phaseBase(done, done), ran("finished", "opened #12")), PhaseNoPullRequest, run, nil, "opened"},
		{"asking, answered since, does not", phaseWith(phaseBase(done, open), ran("asking", "waits for the answer")), PhaseReady, run, nil, "waits"},
		{"blocked, passed since, does not", phaseWith(phaseBase(done, done), ran("blocked", "blocking findings"), reviewed(1, VerdictPass)), PhaseNoPullRequest, run, nil, "blocking"},
		{"idle adds its message to ready", phaseWith(phaseBase(done, open), ran(RunnerIdle, "T-1 is completed but not merged.")), PhaseReady, run, []string{"1 of 2", "T-1 is completed but not merged."}, ""},
		{"idle adds its message to no-pull-request", phaseWith(phaseBase(done, done), ran(RunnerIdle, "T-2 is completed but not merged.")), PhaseNoPullRequest, run, []string{"no pull request", "T-2 is completed but not merged."}, ""},
		{"an old idle message is left out", phaseWith(phaseBase(done, open), ran(RunnerIdle, "T-1 is completed but not merged."), taskEventAfterTheRun), PhaseReady, run, nil, "merged"},

		// A runner that died.
		{"died while running", phaseWith(phaseBase(done, open), ran(RunnerRunning, "")), PhaseStopped, run, []string{"interrupted"}, ""},
		{"died while running, a Task completed since", phaseWith(phaseBase(done, open), ran(RunnerRunning, ""), taskEventAfterTheRun), PhaseStopped, run, []string{"interrupted"}, ""},
		{"died while running, every Task completed since", phaseWith(phaseBase(done, done), ran(RunnerRunning, ""), taskEventAfterTheRun), PhaseNoPullRequest, run, nil, "interrupted"},
		{"died while running, every Task completed since, no gh", phaseWith(phaseBase(done, done), ran(RunnerRunning, ""), taskEventAfterTheRun, unread), PhaseMerge, "", []string{"could not be read"}, "interrupted"},
		{"died in the Change review", phaseWith(phaseBase(done, done), ran(RunnerRunning, ""), atStep(StepChangeReview)), PhaseStopped, run, []string{"interrupted"}, ""},
		{"died with a Claim", phaseWith(phaseBase(claimed, open), runnerClaims("T-1")), PhaseStopped, run, []string{"interrupted"}, ""},
		{"died, and the next runner works elsewhere", phaseWith(phaseBase(claimed, open), runnerClaims("T-1"), ran(RunnerRunning, ""), alive, func(in *PhaseInput) { in.Runner.Started = in.Runner.At.Add(time.Hour) }), PhaseStopped, run, []string{"interrupted"}, ""},

		// Pull requests that are not known, or do not count.
		{"gh cannot be read", phaseWith(phaseBase(done, done), unread), PhaseMerge, "", []string{"could not be read", "not logged in"}, "no pull request"},
		{"stopped before a gh that cannot be read", phaseWith(phaseBase(done, done), unread, ran(RunnerFailed, "pushing failed")), PhaseStopped, run, nil, ""},
		{"gh cannot be read, Tasks left", phaseWith(phaseBase(done, open), unread), PhaseReady, run, nil, "read"},
		{"a pull request closed without a merge", phaseWith(phaseBase(done, done), pullRequest(12, PullRequestClosed)), PhaseNoPullRequest, run, nil, ""},
		{"one of two merged", phaseWith(phaseBase(done, done), pullRequest(12, PullRequestMerged), pullRequest(14, PullRequestOpen)), PhaseMerge, "", []string{"#14"}, ""},
		{"an acknowledged Finding", phaseWith(phaseBase(done, done), hasFindings, func(in *PhaseInput) {
			for i := range in.Checks[0].Findings {
				in.Checks[0].Findings[i].Acknowledged = true
			}
		}), PhaseNoPullRequest, run, nil, ""},

		{"a state without a step", phaseWith(phaseBase(done, done), alive, ran(RunnerRunning, "")), PhaseReviewing, "", []string{"Every Task is completed"}, ""},
		{"a plan.md without Tasks", phaseWith(phaseBase(), func(in *PhaseInput) { in.Plan = []byte("## Context\n") }), PhaseReady, "", []string{"no Tasks"}, ""},
	}
	atWork := []PhaseName{PhaseStuck, PhaseWorking, PhaseReviewing, PhaseQueued}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			got, ok := PhaseOf(c.in)
			if !ok || got.Name != c.want {
				t.Fatalf("phase = %+v (ok %v), want %s", got, ok, c.want)
			}
			if got.Command != c.command {
				t.Errorf("command = %q, want %q", got.Command, c.command)
			}
			if got.Message == "" || strings.Contains(got.Message, "\n") {
				t.Errorf("message = %q, want one line", got.Message)
			}
			for _, s := range c.says {
				if !strings.Contains(got.Message, s) {
					t.Errorf("message = %q, want %q in it", got.Message, s)
				}
			}
			if c.not != "" && strings.Contains(got.Message, c.not) {
				t.Errorf("message = %q, says %q", got.Message, c.not)
			}
			want := []Person{phaseAda}
			if slices.Contains(atWork, c.want) && c.command != resume {
				want = nil
			}
			if !slices.Equal(got.WaitsOn, want) {
				t.Errorf("waits on %v, want %v", got.WaitsOn, want)
			}
		})
	}
}

// AC-1: exactly the approved and in-progress plans have a phase.
func TestPhaseOfOnlyWherePlansHaveWork(t *testing.T) {
	t.Parallel()
	for st, want := range map[State]bool{
		StateDraft: false, StateInReview: false, StateApproved: true, StateInProgress: true,
		StateDone: false, StateClosed: false, StateInvalid: false,
	} {
		in := phaseBase(TaskOpen, TaskOpen)
		in.Status.State = st
		if p, ok := PhaseOf(in); ok != want || !want && p.Name != "" {
			t.Errorf("%s: phase %+v, ok %v, want ok %v", st, p, ok, want)
		}
	}
}

// AC-2: since is the time of the valid Event that gave the Task its state.
func TestTaskSince(t *testing.T) {
	t.Parallel()
	plan := ulid.MustNew(1, nil)
	ev := func(n int, typ EventType, by Person, task string) Event {
		return Event{ID: ulid.MustNew(uint64(n), nil), Type: typ, Plan: plan, Author: by, At: phaseAt.Add(time.Duration(n) * time.Minute), Task: task}
	}
	released := ev(5, Released, phaseBen, "T-1")
	released.Handoff = phaseHandoff.String()
	events := []Event{
		ev(1, Created, phaseAda, ""), ev(2, Submitted, phaseAda, ""),
		ev(3, Claimed, phaseBen, "T-1"),
		ev(4, Claimed, phaseAda, "T-1"), // lost to Ben's
		released,
		ev(6, Claimed, phaseAda, "T-2"),
	}
	got := TaskSince(plan, events, "blob")
	if len(got) != 2 || !got["T-1"].Equal(released.At) || !got["T-2"].Equal(events[5].At) {
		t.Errorf("since = %v", got)
	}
	if got := TaskSince(plan, events[:4], "blob"); !got["T-1"].Equal(events[2].At) {
		t.Errorf("a Claim that lost counts: %v", got)
	}
}

// Plan bfc-8dfc AC-10: a step that waits at the limit does not work.
func TestAStepAtTheLimitDoesNotWork(t *testing.T) {
	t.Parallel()
	for _, step := range []string{StepChangeReview, StepPullRequest} {
		in := phaseWith(phaseBase(TaskCompleted, TaskCompleted), alive, ran(RunnerRunning, ""), atStep(step))
		if got := StepsOf(in); len(got) != 1 || got[0].State != StepWorking {
			t.Errorf("%s works: %+v", step, got)
		}
		if got := StepsOf(phaseWith(in, waitsAtLimit(step))); len(got) != 0 {
			t.Errorf("%s at the limit: %+v", step, got)
		}
	}
}
