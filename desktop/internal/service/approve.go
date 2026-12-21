package service

import (
	"context"

	"github.com/admSla99/BeforeCode/desktop/internal/bfccli"
)

// GateResult is the plan after a Gate of the Desktop app, as bfc approve
// --json and bfc submit --json print it.
type GateResult struct {
	ShortID           string   `json:"short_id"`
	State             string   `json:"state"`
	Approvals         int      `json:"approvals"`
	RequiredApprovals int      `json:"required_approvals"`
	Approvers         []string `json:"approvers"`
}

// Approve approves the plan id with bfc approve, a Gate of the Desktop
// app (ADR 0027); a note that is not empty goes with -m. bfc
// decides whether the viewer may; its refusal is the error. A sync
// follows, so others see the Approval, and a wake of the First mate.
func (s *Service) Approve(dir, id, note string) (GateResult, error) {
	args := []string{"approve", id}
	if note != "" {
		args = append(args, "-m", note)
	}
	a, err := bfccli.JSON[GateResult](context.Background(), s.bfc, dir, append(args, "--json")...)
	if err != nil {
		return GateResult{}, err
	}
	go s.syncAndWake(dir)
	return a, nil
}
