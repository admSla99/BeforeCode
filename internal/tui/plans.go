package tui

import (
	"context"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/admSla99/BeforeCode/internal/core"
)

// Plans is where the screens get plans from and change them. cmd/bfc
// implements it on the Plans ref with the same code as the CLI; tests use
// a fake.
type Plans interface {
	// Load returns every plan, newest activity first. It returns a
	// *NotSetUpError when the repository has no Plans ref.
	Load(ctx context.Context) ([]PlanRow, error)
	// NewPlan returns a command that creates a plan with this title, the
	// way bfc new does (the editor opens on intent.md), and then produces a
	// PlanCreatedMsg.
	NewPlan(title string) tea.Cmd
	// Detail returns one plan, named by its Short ID.
	Detail(ctx context.Context, shortID string) (PlanDetail, error)
	// Edit returns a command that opens doc of the plan in the editor, the
	// way bfc edit does, and then produces a PlanEditedMsg.
	Edit(shortID string, doc Doc) tea.Cmd
	// Review writes the event of a review action, the way the CLI command
	// of the same name does. reason is used by ActionRequestChanges,
	// ActionClose and ActionDone only; for the last two it may be empty.
	Review(ctx context.Context, shortID string, a ReviewAction, reason string) error
	// Ask writes a Message on the plan the way bfc ask does: a Question
	// when to is not empty, else the start of a Thread. ref is "" for the
	// whole plan. It refuses an addressee that is neither an email address
	// nor ai. It returns the ULID of the Message.
	Ask(ctx context.Context, shortID string, to []string, ref, body string) (string, error)
	// Reply writes a reply to the Message with this ULID, the way bfc reply
	// does; with addressees in to, the reply is also a Question (bfc reply
	// --to). It returns the ULID of the reply.
	Reply(ctx context.Context, messageID string, to []string, body string) (string, error)
	// Inbox returns what waits on the current user, as bfc inbox does, and
	// their work (core.WorkOf). It returns a *NotSetUpError when the
	// repository has no Plans ref.
	Inbox(ctx context.Context) (InboxData, error)
	// MergeSummary returns what the Inbox shows of a plan that waits for the
	// merge of its pull request pr (core.SummarizeMerge), read fresh.
	MergeSummary(ctx context.Context, shortID string, pr int) (core.MergeSummary, error)
	// Claim takes the Task of the plan as the current user, the way
	// bfc claim does; a Claim that loses fails with its error.
	Claim(ctx context.Context, shortID, task string) error
	// Acknowledge writes the Acknowledgement of the plan check with this
	// ULID and the reason, the way bfc acknowledge does. Only the plan
	// author may, and only for a check with something unacknowledged
	// (core.CheckAcknowledge); inside an agent it refuses like a Gate.
	Acknowledge(ctx context.Context, checkID, reason string) error
}

// InboxData is what the Inbox shows: what waits on the current user (Me)
// and their work.
type InboxData struct {
	Retries map[string]map[string]string
	Me      core.Person
	Waiting core.Waiting
	Work    core.Work
}

// PlanRow is what the plan list shows of one Plan.
type PlanRow struct {
	ShortID      string
	State        core.State
	Title        string
	Author       string // email; empty for an invalid plan
	LastActivity time.Time
	// MergedPRs and CountedPRs are the numbers of merged and of counted
	// (open or merged) pull requests of an in-progress plan, as gh reports
	// them (plan bfc-1qqj); 0 for other plans and without gh.
	MergedPRs, CountedPRs int
}

// PlanDetail is what the plan detail shows of one Plan.
type PlanDetail struct {
	ShortID           string
	Title             string
	State             core.State
	Author            string   // email
	RequiredApprovals int      // 0 outside a review round
	Approvers         []string // emails of the valid Approvals
	Intent, Plan      []byte   // nil when missing
	// Rigor is the level the plan works under: quick, default or careful
	// (issue #232).
	Rigor string
	// Actions are the review actions the current user may take now.
	Actions []ReviewAction
	// BlockingQuestions is the number of open Questions that alone keep the
	// current user from approving; 0 when they could not approve anyway.
	BlockingQuestions int
	// GrillBlocking is set when every one of the BlockingQuestions is a
	// Grill Question, which only the plan author answers or skips (ADR 0019).
	GrillBlocking bool
	// SkippableGrillQuestions is the number of open Grill Questions the
	// current user may answer or skip in the Grill: the plan author's.
	SkippableGrillQuestions int
	// SkippedGrillQuestions is the number of Grill Questions skipped and
	// not answered later.
	SkippedGrillQuestions int
	// Editable is true when the documents may be edited (not closed or
	// done).
	Editable bool
	// DoneWarnings are what is unfinished when the plan is marked done:
	// Tasks not completed, Findings nobody acknowledged.
	DoneWarnings []string
	// CheckProblems keep the plan from done under a required plan check
	// (ADR 0035): then done asks for the reason to skip the check instead.
	CheckProblems []string
	// CheckablePRs are the pull requests a new plan check would bring up
	// to date, filled only when check.run is auto.
	CheckablePRs []int
	// MergedPRs are, for an in-progress plan, the numbers of its merged
	// pull requests as gh reports them, and CountedPRs those of its open
	// and merged ones; for a done plan MergedPRs are the pull requests it
	// was finished for (the merged_prs of its done Event). Both are nil
	// without them, and without gh (plan bfc-1qqj).
	MergedPRs, CountedPRs []int
	// PullRequestsStale is set when what the detail shows of the pull
	// requests of an in-progress plan is missing or old: the screen then
	// reads them (PullRequestReader) and loads the plan again.
	// PullRequestsUnread is set with it while nothing is known of them yet;
	// Actions then has no done (plan bfc-pn5b).
	PullRequestsStale, PullRequestsUnread bool
	// Tasks are the Tasks of plan.md in its order, with their state.
	Tasks []TaskRow
	// CanImplement is set when an agent may be started on the Tasks now
	// (core.CheckImplement, ADR 0020). ImplementHint says why it may not
	// when only the plan's branch is in the way, such as several branches
	// that carry the Short ID; "" otherwise.
	CanImplement  bool
	ImplementHint string
	// ImplementBranch is the branch the agent switches to with bfc start
	// when the plan is not the Current plan, and ImplementBranchKind where
	// it comes from: "local", "from <remote>" or "new" (ADR 0025). Both are
	// "" on the Current plan.
	ImplementBranch     string
	ImplementBranchKind string
	// Messages are the Discussion in core.Discussion order, and
	// OpenQuestions the number of its open Questions.
	Messages      []MessageRow
	OpenQuestions int
	// Refs are what a new Message may be about, in the order the picker
	// lists them: the whole plan, intent.md, each heading and each AC.
	Refs []RefChoice
	// Checks are the newest plan check of each pull request, by pull
	// request number (core.PullRequestChecks).
	Checks []CheckRow
}

// PullRequestReader reads the pull requests of an in-progress plan from
// GitHub, which Detail does not wait for (plan bfc-pn5b). The next Detail
// shows what it read, also when GitHub could not be asked; an error means
// that nothing was read.
type PullRequestReader interface {
	ReadPullRequests(ctx context.Context, shortID string) error
}

// AllMerged reports whether every counted pull request of an in-progress
// plan is merged, with at least one (core.MergeState).
func (d PlanDetail) AllMerged() bool {
	return d.State == core.StateInProgress && len(d.CountedPRs) > 0 && len(d.MergedPRs) == len(d.CountedPRs)
}

// CheckRow is what the checks tab shows of the newest plan check of one
// pull request.
type CheckRow struct {
	ID    string // the ULID of the check
	PR    int
	At    time.Time
	Stale bool // it checked another plan.md than the current one
	// Findings say what each Finding is, as bfc show lists them ("not
	// met: AC-n" or "out of scope: …"); Unverified are the criteria the
	// check could not verify.
	Findings   []string
	Unverified []string
	// AcknowledgedBy and Acknowledgement are the author and the first line
	// of the reason of its Acknowledgement; "" without one.
	AcknowledgedBy, Acknowledgement string
	// CanAcknowledge is set when the current user may acknowledge it now
	// (core.CheckAcknowledge, and not inside an agent).
	CanAcknowledge bool
}

// MessageRow is what the discussion tab shows of one Message.
type MessageRow struct {
	ID       string
	Depth    int    // 0 for the first Message of a Thread, 1 for a reply, …
	By       string // the author, with the harness when an agent wrote it
	AI       bool   // an agent wrote it
	At       time.Time
	To       []string // the addressees of a Question
	Ref      string
	Stale    bool // Ref names a heading or AC plan.md no longer has
	Question bool
	Answered bool
	// SkippedBy is the author of the skip when the Question's answer is a
	// skip (ADR 0019); "" otherwise.
	SkippedBy string
	Body      string
}

// RefChoice is one entry of the ref picker: Label is shown, Ref is
// written ("" for the whole plan).
type RefChoice struct {
	Label string
	Ref   string
}

// TaskRow is what the tasks tab shows of one Task.
type TaskRow struct {
	RetryModel string
	ID         string
	Text       string
	State      core.TaskState
	Holder     string // the name of the holder, or of the last one; "" while open
	Mine       bool   // the current user holds it
	Latest     string // the first line of the latest Handoff, "" without one
	Handoffs   []HandoffRow
}

// HandoffRow is one Handoff of a Task, oldest first.
type HandoffRow struct {
	ID   string
	By   string // the author, with the harness when an agent wrote it
	Done bool   // completed; released otherwise
	Note string
	// Evidence is the Evidence of the Handoff as bfc show prints it, one
	// line each; nil for a released Handoff without any.
	Evidence []string
}

// Doc names one of the two documents of a Plan.
type Doc int

// The documents of a Plan, and the tasks, discussion and checks tabs of
// the detail, which are no documents.
const (
	DocPlan Doc = iota
	DocIntent
	DocTasks
	DocDiscussion
	DocChecks
)

// docTabs are the tabs of the detail in the order Tab goes through them.
var docTabs = []Doc{DocPlan, DocIntent, DocTasks, DocDiscussion, DocChecks}

// next is the tab the Tab key switches to: from plan.md, where the detail
// opens, to intent.md, tasks, discussion, checks, then back to plan.md.
func (d Doc) next() Doc {
	for i, t := range docTabs {
		if t == d {
			return docTabs[(i+1)%len(docTabs)]
		}
	}
	return DocPlan
}

// Editable reports whether d is a document the editor opens; the tasks,
// discussion and checks tabs are not.
func (d Doc) Editable() bool { return d == DocPlan || d == DocIntent }

func (d Doc) String() string {
	switch d {
	case DocIntent:
		return "intent.md"
	case DocTasks:
		return "tasks"
	case DocDiscussion:
		return "discussion"
	case DocChecks:
		return "checks"
	}
	return "plan.md"
}

// ReviewAction is a review command, named like the CLI command.
type ReviewAction string

// The review actions of the TUI, in the order the help line lists them.
const (
	ActionSubmit         ReviewAction = "submit"
	ActionApprove        ReviewAction = "approve"
	ActionRequestChanges ReviewAction = "request-changes"
	ActionClose          ReviewAction = "close"
	ActionDone           ReviewAction = "done"
	// ActionDoneSkipCheck marks the plan done without a passing plan
	// check, for the reason given (bfc done --skip-check, ADR 0035). No key
	// starts it: done does when the check keeps the plan from done.
	ActionDoneSkipCheck ReviewAction = "done --skip-check"
	// ActionDoneMerged marks the plan done because every counted pull
	// request is merged: the done Event names them (plan bfc-1qqj). No key
	// starts it: done does when PlanDetail says they are all merged.
	ActionDoneMerged ReviewAction = "done (merged)"
)

var reviewActionOrder = []ReviewAction{ActionSubmit, ActionApprove, ActionRequestChanges, ActionClose, ActionDone}

// PlanCreatedMsg reports the end of a NewPlan command. Err is nil when a
// plan was created.
type PlanCreatedMsg struct{ Err error }

// PlanEditedMsg reports the end of an Edit command. Changed is true when a
// new version of the document was committed.
type PlanEditedMsg struct {
	Err     error
	Changed bool
}

// MessageWrittenMsg reports a Message written from the discussion tab; a
// nil Err is a local change, after which the app syncs. ID is the ULID of
// the Message, and AskedAI is set when it is a Question to ai, which the
// AI answers next.
type MessageWrittenMsg struct {
	ID      string
	AskedAI bool
	Err     error
}

// NotSetUpError means the repository has no Plans ref. Advice, when set, is
// the CLI's precise advice, for example that the remote already has plans.
type NotSetUpError struct{ Advice string }

func (e *NotSetUpError) Error() string {
	if e.Advice == "" {
		return "BeforeCode is not set up in this repository"
	}
	return e.Advice
}
