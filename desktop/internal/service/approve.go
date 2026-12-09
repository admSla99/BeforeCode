package service

import (
	"context"

	"github.com/admSla99/BeforeCode/desktop/internal/bfccli"
)

// Approved is the plan after an Approval, as bfc approve --json prints it.
type Approved struct {
	ShortID           string   `json:"short_id"`
	State             string   `json:"state"`
	Approvals         int      `json:"approvals"`
	RequiredApprovals int      `json:"required_approvals"`
	Approvers         []string `json:"approvers"`
}

// Approve approves the plan id with bfc approve, the only Gate of the
// Desktop app (ADR 0026); a note that is not empty goes with -m. bfc
// decides whether the viewer may; its refusal is the error. A sync
// follows, so others see the Approval.
func (s *Service) Approve(dir, id, note string) (Approved, error) {
	args := []string{"approve", id}
	if note != "" {
		args = append(args, "-m", note)
	}
	a, err := bfccli.JSON[Approved](context.Background(), s.bfc, dir, append(args, "--json")...)
	if err != nil {
		return Approved{}, err
	}
	go s.SyncNow(dir)
	return a, nil
}
