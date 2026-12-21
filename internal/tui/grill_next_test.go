package tui

import (
	"reflect"
	"testing"
)

// Issue #263 AC-4 owns this rule: the Grill screen and bfc grill take the
// next step of a Grill from GrillSnapshot.NextTurn.
func TestGrillNextTurn(t *testing.T) {
	t.Parallel()
	answered := func(round int, text, answer string) GrillQuestion {
		return GrillQuestion{ID: text, Text: text, Answer: answer, Round: round}
	}
	skipped := GrillQuestion{ID: "Q2", Text: "Q2", Round: 1, Skipped: true}
	tests := []struct {
		name string
		snap GrillSnapshot
		want GrillTurn
		ok   bool
	}{
		{"no Question yet asks round 1", GrillSnapshot{}, GrillTurn{Kind: TurnAsk, Round: 1}, true},
		{"an answered round asks the next with its answers, a skip marked",
			GrillSnapshot{Questions: []GrillQuestion{answered(1, "Q1", "A1"), skipped}},
			GrillTurn{Kind: TurnAsk, Round: 2, Answers: []GrillAnswer{{"Q1", "A1"}, {"Q2", skippedAnswer}}}, true},
		{"an open Question waits",
			GrillSnapshot{Questions: []GrillQuestion{answered(1, "Q1", "A1"), {ID: "Q2", Text: "Q2", Round: 1, Open: true}}},
			GrillTurn{}, false},
		{"round 3 answered writes plan.md",
			GrillSnapshot{Questions: []GrillQuestion{answered(3, "Q3", "A3")}},
			GrillTurn{Kind: TurnWritePlan}, true},
		{"round 3 answered adapts a written plan.md",
			GrillSnapshot{PlanWritten: true, Questions: []GrillQuestion{answered(3, "Q3", "A3")}},
			GrillTurn{Kind: TurnWritePlan, Force: true}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, ok := tt.snap.NextTurn()
			if ok != tt.ok || !reflect.DeepEqual(got, tt.want) {
				t.Errorf("NextTurn() = %+v, %v, want %+v, %v", got, ok, tt.want, tt.ok)
			}
		})
	}
}
