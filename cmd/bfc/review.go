package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/admSla99/BeforeCode/internal/config"
	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/index"
	"github.com/admSla99/BeforeCode/internal/store"
)

func newSubmitCmd() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "submit <id> [--json]",
		Short: "Submit a draft plan for review",
		Long: `Submit a draft plan for review. plan.md must have the required sections and
at least one acceptance criterion. The number of Approvals the plan needs is
read from approval.required_approvals in .beforecode/config.yaml now (1
without a config file) and stays fixed for this review round.

--json prints the plan afterwards, like bfc approve --json: its state, the
Approvals, the required Approvals and the approvers.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !asJSON {
				return runReview(cmd, args[0], core.Submitted, "")
			}
			return runReviewJSON(cmd, args[0], core.Submitted, "")
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "print the plan after the submit as JSON")
	return cmd
}

func newApproveCmd() *cobra.Command {
	var note string
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "approve <id> [-m <note>] [--json]",
		Short: "Approve the current plan.md of a plan in review",
		Long: `Approve the current version of plan.md of a plan in review. The plan author
cannot approve their own plan, unless it was submitted under self-approval
(approval.required_approvals: 0). An Approval counts only while plan.md stays
exactly as approved; after an edit the plan needs new Approvals.

Under self-approval the author approves their own draft in one step: it is
submitted and approved in the same commit (ADR 0049).

-m adds a note, stored as a Message of the plan in the same commit and named
by the approved Event. --json prints the plan afterwards: its state, the
Approvals, the required Approvals and the approvers.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !asJSON {
				return runReview(cmd, args[0], core.Approved, note)
			}
			return runReviewJSON(cmd, args[0], core.Approved, note)
		},
	}
	cmd.Flags().StringVarP(&note, "message", "m", "", "a note, stored as a Message of the plan")
	cmd.Flags().BoolVar(&asJSON, "json", false, "print the plan after the approval as JSON")
	return cmd
}

func newRequestChangesCmd() *cobra.Command {
	var reason string
	cmd := &cobra.Command{
		Use:   "request-changes <id> -m <reason>",
		Short: "Send a plan in review back to draft, with the reason",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runReview(cmd, args[0], core.ChangesRequested, reason)
		},
	}
	cmd.Flags().StringVarP(&reason, "message", "m", "", "the reason, stored as a Message of the plan (required)")
	_ = cmd.MarkFlagRequired("message")
	return cmd
}

func newWithdrawCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "withdraw <id>",
		Short: "Take your plan back out of review, to draft",
		Long: `Take a plan in review or approved back to draft, to change it without
waiting for a reviewer. Only the plan author can withdraw. The review round
ends: its Approvals no longer count, and the next bfc submit needs new ones.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runReview(cmd, args[0], core.Withdrawn, "")
		},
	}
}

func newCloseCmd() *cobra.Command {
	var reason string
	cmd := &cobra.Command{
		Use:   "close <id> [-m <reason>]",
		Short: "Close a plan for good",
		Long: `Close a plan that will not be done, or that was finished outside BeforeCode.
Anyone may close a plan, in any state. Closed is final: the plan can no
longer be edited, submitted or reviewed, and bfc list hides it unless asked
with --state closed or --all. The reason, if given, is stored as a Message
of the plan.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runReview(cmd, args[0], core.Closed, reason)
		},
	}
	cmd.Flags().StringVarP(&reason, "message", "m", "", "the reason, stored as a Message of the plan")
	return cmd
}

// reviewAction is one review command: the event type it writes, how it is
// checked, and how its result is reported.
type reviewAction struct {
	command string // the bfc command, also used in the commit message
	// planBlob says whether the event records the plan_blob of plan.md
	// (ADR 0002 section 4).
	planBlob bool
	check    func(v index.Plan, actor core.Person, reason string) error
	// detail describes the plan after the event; nil prints the
	// Approvals.
	detail func(st core.Status) string
}

var reviewActions = map[core.EventType]reviewAction{
	core.Submitted: {
		command: "submit", planBlob: true,
		check: func(v index.Plan, actor core.Person, _ string) error {
			return core.CheckSubmit(v.Status, actor, v.Plan)
		},
		detail: func(st core.Status) string {
			if st.RequiredApprovals == 1 {
				return "needs 1 approval"
			}
			return fmt.Sprintf("needs %d approvals", st.RequiredApprovals)
		},
	},
	core.Approved: {
		command: "approve", planBlob: true,
		check: func(v index.Plan, actor core.Person, _ string) error { return core.CheckApprove(v.Status, actor) },
	},
	core.ChangesRequested: {
		command: "request-changes", planBlob: true,
		check: func(v index.Plan, actor core.Person, reason string) error {
			return core.CheckRequestChanges(v.Status, actor, reason)
		},
		detail: func(core.Status) string { return "changes requested" },
	},
	core.Withdrawn: {
		command: "withdraw",
		check:   func(v index.Plan, actor core.Person, _ string) error { return core.CheckWithdraw(v.Status, actor) },
		detail:  func(core.Status) string { return "withdrawn" },
	},
	core.Closed: {
		command: "close",
		check:   func(v index.Plan, actor core.Person, _ string) error { return core.CheckClose(v.Status, actor) },
		detail:  func(core.Status) string { return "final" },
	},
	core.Done: {
		command: "done", planBlob: true,
		check:  func(v index.Plan, _ core.Person, _ string) error { return core.CheckDone(v.Status) },
		detail: func(core.Status) string { return "final" },
	},
}

// runReview checks that the event fits the plan and its author, writes it
// (with the reason as a Message for changes-requested, and for closed and
// done when one is given) as one commit, and prints the new state.
func runReview(cmd *cobra.Command, query string, typ core.EventType, reason string) error {
	s, err := openPlans(cmd, forWriting)
	if err != nil {
		return err
	}
	after, err := writeReview(cmd.Context(), s, query, typ, reason)
	if err != nil {
		return err
	}
	detail := fmt.Sprintf("%d of %d approvals", len(after.Status.Approvers), after.Status.RequiredApprovals)
	if action := reviewActions[typ]; action.detail != nil {
		detail = action.detail(after.Status)
	}
	_, err = fmt.Fprintf(cmd.OutOrStdout(), "%s  %s (%s)\n", after.ShortID, after.Status.State, detail)
	return err
}

// runReviewJSON is runReview that prints the plan afterwards as JSON: the
// fields of bfc list --json and the approvers. bfc submit --json and bfc
// approve --json print it.
func runReviewJSON(cmd *cobra.Command, query string, typ core.EventType, reason string) error {
	s, err := openPlans(cmd, forWriting)
	if err != nil {
		return err
	}
	after, err := writeReview(cmd.Context(), s, query, typ, reason)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(cmd.OutOrStdout())
	enc.SetIndent("", "  ")
	return enc.Encode(struct {
		planJSON
		Approvers []string `json:"approvers"`
	}{toPlanJSON(after), append([]string{}, after.Status.Approvers...)})
}

// writeReview checks that the event fits the plan and the current user,
// writes it (with the reason as a Message for changes-requested, and for
// closed when one is given) as one commit, and returns the plan afterwards. It prints nothing, so the CLI
// and the TUI share it.
func writeReview(ctx context.Context, s *store.Store, query string, typ core.EventType, reason string) (index.Plan, error) {
	return writeEvent(ctx, s, query, typ, reason, false, nil)
}

// writeDone is writeReview of a done Event, with skip_check set when the
// plan is done without a passing plan check (ADR 0035), and merged_prs
// naming the merged pull requests it is done for (plan bfc-1qqj), nil for
// an ordinary done.
func writeDone(ctx context.Context, s *store.Store, query, reason string, skipCheck bool, mergedPRs []int) (index.Plan, error) {
	return writeEvent(ctx, s, query, core.Done, reason, skipCheck, mergedPRs)
}

// writeEvent is writeReview with the skip_check and merged_prs of a done
// Event.
func writeEvent(ctx context.Context, s *store.Store, query string, typ core.EventType, reason string, skipCheck bool, mergedPRs []int) (index.Plan, error) {
	action := reviewActions[typ]
	v, err := resolvePlan(ctx, s, query)
	if err != nil {
		return index.Plan{}, err
	}
	actor, err := currentUser(ctx, s)
	if err != nil {
		return index.Plan{}, err
	}
	// An invalid plan has no stored Short ID; name it in refusals by the
	// one bfc list shows.
	if v.Status.ShortID == "" {
		v.Status.ShortID = v.ShortID
	}
	required := 0
	if typ == core.Submitted || typ == core.Approved {
		if required, err = requiredApprovals(s); err != nil {
			return index.Plan{}, err
		}
	}
	// 0 is self-approval (ADR 0016), under which approving one's own draft
	// submits it too.
	submits := typ == core.Approved && core.ApproveSubmits(v.Status, actor, required == 0)
	check := action.check
	if submits {
		check = reviewActions[core.Submitted].check
	}
	if err := check(v, actor, reason); err != nil {
		return index.Plan{}, err
	}
	if typ == core.Approved {
		// An open Question blocks approval (ADR 0002 section 4).
		msgs, err := readMessages(ctx, s, v.ID)
		if err != nil {
			return index.Plan{}, err
		}
		if err := core.CheckOpenQuestions(v.Status, core.OpenQuestions(msgs)); err != nil {
			return index.Plan{}, err
		}
	}

	now := time.Now()
	sp := spokenOf(ctx)
	e := core.Event{Type: typ, Plan: v.ID, Author: actor, At: now, Agent: sp.agent, Words: sp.words, SkipCheck: skipCheck && typ == core.Done}
	if typ == core.Done {
		e.MergedPRs = mergedPRs
	}
	if typ == core.Submitted {
		e.RequiredApprovals, e.SelfApproval = required, required == 0
	}
	if action.planBlob {
		e.PlanBlob, err = s.ObjectID(ctx, core.PlanDir(v.ID)+"/plan.md")
		switch {
		case errors.Is(err, store.ErrNotFound) && typ == core.Approved:
			return index.Plan{}, fmt.Errorf("%s has no plan.md to approve; run bfc doctor", v.ShortID)
		case errors.Is(err, store.ErrNotFound):
			e.PlanBlob = ""
		case err != nil:
			return index.Plan{}, err
		}
	}

	ids, err := eventIDs(ctx, s, v.ID, now)
	if err != nil {
		return index.Plan{}, err
	}
	dir := core.PlanDir(v.ID)
	files := map[string][]byte{}
	// The reason is a Message: always for changes-requested, and for
	// closed, done and approved (a note, bfc-e7ma) when one is given.
	if typ == core.ChangesRequested || (typ == core.Closed || typ == core.Done || typ == core.Approved) && strings.TrimSpace(reason) != "" {
		msg := ids.Next()
		files[core.MessagePath(v.ID, msg)] = core.EncodeMessage(core.Message{Author: actor, At: now, Body: reason})
		e.Message = msg.String()
	}
	if submits {
		sub := e
		sub.ID, sub.Type, sub.Message, sub.SelfApproval = ids.Next(), core.Submitted, "", true
		files[dir+"/events/"+sub.ID.String()+".yaml"] = core.EncodeEvent(sub)
	}
	e.ID = ids.Next()
	files[dir+"/events/"+e.ID.String()+".yaml"] = core.EncodeEvent(e)
	if _, err := s.Write(ctx, "bfc "+action.command+" "+v.ShortID, files); err != nil {
		return index.Plan{}, err
	}
	afterWrite(ctx)
	if err := checkCounted(ctx, s, v.ID, v.ShortID, e.ID); err != nil {
		return index.Plan{}, err
	}

	after, err := loadPlan(ctx, s, v.ID)
	after.ShortID = v.ShortID
	return after, err
}

// currentUser is the person git names as the commit author.
func currentUser(ctx context.Context, s *store.Store) (core.Person, error) {
	r := readingOf(ctx)
	if r != nil && r.me != nil {
		return *r.me, nil
	}
	name, email, err := s.Author(ctx)
	me := core.Person{Name: name, Email: email}
	if r != nil && err == nil {
		r.me = &me
	}
	return me, err
}

// requiredApprovals is the Approval policy in force now:
// approval.required_approvals from the config file, or 1 without one.
func requiredApprovals(s *store.Store) (int, error) {
	cfg, found, err := readConfig(s)
	if err != nil || !found {
		return 1, err
	}
	return cfg.RequiredApprovals, nil
}

// selfApproval reports whether the policy in force now is self-approval, for
// what bfc offers. A config it cannot read offers nothing; the Gate itself
// names the error.
func selfApproval(s *store.Store) bool {
	required, err := requiredApprovals(s)
	return err == nil && required == 0
}

// readConfig reads .beforecode/config.yaml from the working tree. found is
// false when there is no such file.
func readConfig(s *store.Store) (cfg config.Config, found bool, err error) {
	return readConfigIn(s.Root())
}

// claudeSettings returns what bfc starts Claude Code with: the command, and
// the model of every run that bfc starts, "" when claude.models is not set
// (ADR 0041).
func claudeSettings(s *store.Store) (command, model string, err error) {
	cfg, found, err := readConfig(s)
	if err != nil {
		return "", "", err
	}
	if !found {
		return config.DefaultClaudeCommand, "", nil
	}
	return cfg.Command(), cfg.Model(), nil
}

// readConfigIn reads .beforecode/config.yaml of the repository at root.
func readConfigIn(root string) (cfg config.Config, found bool, err error) {
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(config.Path)))
	if errors.Is(err, fs.ErrNotExist) {
		return config.Config{}, false, nil
	}
	if err != nil {
		return config.Config{}, false, err
	}
	cfg, err = config.Parse(data)
	return cfg, err == nil, err
}
