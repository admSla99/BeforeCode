package tui

import (
	"testing"
	"time"
)

// Issue #232 AC-1: the status bar of the plan detail shows the rigor in force.
func TestTheDetailShowsTheRigorInForce(t *testing.T) {
	f := inProgressTeam()
	d := f.details["bfc-5v7x"]
	d.Rigor = "careful"
	f.details["bfc-5v7x"] = d
	tm := startAppWith(t, f, AppOptions{Interval: time.Hour, Local: true})

	waitFor(t, tm, "rigor: careful")
}
