package core

import (
	"errors"
	"fmt"
)

// ErrNotCurrentPlan is the refusal of CheckImplement for a plan that may be
// implemented but is not the Current plan of this clone: the edit hook
// would block the agent (ADR 0011), and only the person switches the branch
// with bfc start (ADR 0009).
var ErrNotCurrentPlan = errors.New("not the Current plan")

// CheckImplement reports why an agent cannot be started on the plan with
// Status st and plan.md plan now, or nil when it can: a person asks for it,
// the plan is approved or in-progress, it has an open or Paused Task, and
// it is the Current plan (current). The Current plan is checked last, so
// that ErrNotCurrentPlan means that bfc start alone is missing. Which
// harness counts as an agent is for the caller to decide.
func CheckImplement(st Status, plan []byte, current, insideAgent bool) error {
	if err := CheckPerson(insideAgent); err != nil {
		return err
	}
	if !HasWork(st.State) {
		return stateError(st, "only an approved or in-progress plan is implemented")
	}
	if _, ok := NextTask(st, plan); !ok {
		return fmt.Errorf("%s has no open or Paused Task", st.ShortID)
	}
	if !current {
		return fmt.Errorf("%s is %w; run bfc start %s first", st.ShortID, ErrNotCurrentPlan, st.ShortID)
	}
	return nil
}
