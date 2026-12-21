package service

import (
	"context"

	"github.com/admSla99/BeforeCode/desktop/internal/bfccli"
)

// Submit sends the draft id to review with bfc submit, the other Gate of
// the Desktop app (ADR 0033). bfc decides whether the viewer may and how
// many Approvals the round needs; its refusal is the error. A sync
// follows, so others see the plan in review.
func (s *Service) Submit(dir, id string) (GateResult, error) {
	g, err := bfccli.JSON[GateResult](context.Background(), s.bfc, dir, "submit", id, "--json")
	if err != nil {
		return GateResult{}, err
	}
	go s.syncAndWake(dir)
	return g, nil
}
