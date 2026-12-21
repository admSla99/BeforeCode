package core

import (
	"fmt"
)

// CheckImplement reports why an agent cannot be started on the plan with
// Status st and plan.md plan now, or nil when it can: a person asks for it,
// the plan is approved or in-progress, and it has an open or Paused Task.
// The plan need not be the Current plan: the agent then runs bfc start
// itself, which the person asked for by starting it (ADR 0025). Which
// harness counts as an agent is for the caller to decide.
func CheckImplement(st Status, plan []byte, insideAgent bool) error {
	if err := CheckPerson(insideAgent); err != nil {
		return err
	}
	if !HasWork(st.State) {
		return stateError(st, "only an approved or in-progress plan is implemented")
	}
	free := false
	for _, t := range TaskViews(st, plan) {
		free = free || t.State.Free()
	}
	if !free {
		return fmt.Errorf("%s has no open or Paused Task", st.ShortID)
	}
	return nil
}
