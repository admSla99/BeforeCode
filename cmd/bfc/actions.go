package main

import (
	"github.com/spf13/cobra"

	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/index"
)

// planAction is one action a user may or may not take on a plan now, with
// the reason when not: the error of its core.Check* rule.
type planAction struct {
	Name    string
	Allowed bool
	Reason  string
}

// Names of the plan actions, in the order bfc show --json lists them. The
// review actions are Gates; comment is not.
const (
	actionSubmit         = "submit"
	actionApprove        = "approve"
	actionRequestChanges = "request-changes"
	actionClose          = "close"
	actionDone           = "done"
	actionComment        = "comment"
)

// planActions decides what the actor may do on the plan v now, given its
// open Questions: each review action with the rule its command checks, an
// open Question blocking approve as in writeEvent, and comment while the
// plan takes Messages. Under selfApproval, the policy in force now, approve
// also covers the author's own draft (ADR 0049). Inside an agent the Gates are left out (ADR 0011).
// The TUI's plan detail and bfc show --json both use it, so they cannot
// drift (plan bfc-e7ma).
func planActions(cmd *cobra.Command, v index.Plan, actor core.Person, open []core.Message, selfApproval bool) []planAction {
	var out []planAction
	add := func(name string, err error) {
		a := planAction{Name: name, Allowed: err == nil}
		if err != nil {
			a.Reason = err.Error()
		}
		out = append(out, a)
	}
	if checkPerson(cmd) == nil {
		add(actionSubmit, core.CheckSubmit(v.Status, actor, v.Plan))
		approve := core.CheckApproveNow(v.Status, actor, v.Plan, selfApproval)
		if approve == nil {
			approve = core.CheckOpenQuestions(v.Status, open)
		}
		add(actionApprove, approve)
		add(actionRequestChanges, core.CheckRequestChanges(v.Status, actor, "a reason"))
		add(actionClose, core.CheckClose(v.Status, actor))
		add(actionDone, core.CheckDone(v.Status))
	}
	add(actionComment, core.CheckWritable(v.Status))
	return out
}

// allowed reports whether the action with this name is among the allowed.
func allowed(actions []planAction, name string) bool {
	for _, a := range actions {
		if a.Name == name {
			return a.Allowed
		}
	}
	return false
}
