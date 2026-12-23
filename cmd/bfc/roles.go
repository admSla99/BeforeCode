package main

import (
	"fmt"
	"slices"

	"github.com/admSla99/BeforeCode/internal/agent"
)

// This file has what a session of each role starts with beside its own preset
// (ADR 0051): the built-in tools it is offered and how hard it thinks. The
// presets, one function beside the owner of each role, say what the session
// may do with them.

// roleSettings are the settings of one role.
type roleSettings struct {
	// tools are the built-in tools that Claude Code offers.
	tools []string
	// effort is how hard the model thinks.
	effort string
}

var (
	offeredToRead = []string{"Bash", "Read", "Grep", "Glob"}
	offeredToEdit = []string{"Bash", "Read", "Edit", "Write", "Grep", "Glob"}
)

// The efforts of the roles.
const (
	effortLow    = "low"
	effortMedium = "medium"
	effortHigh   = "high"
)

// roleTable has the defaults of every role. Planning and the independent
// review think more, because a mistake there costs most later.
var roleTable = map[string]roleSettings{
	roleTask:        {tools: offeredToEdit, effort: effortMedium},
	roleReviewFix:   {tools: offeredToEdit, effort: effortMedium},
	roleReview:      {tools: offeredToRead, effort: effortHigh},
	roleGrill:       {tools: offeredToRead, effort: effortHigh},
	roleWritePlan:   {tools: offeredToRead, effort: effortHigh},
	roleFirstmate:   {tools: offeredToRead, effort: effortMedium},
	roleThread:      {tools: offeredToRead, effort: effortMedium},
	rolePlanCheck:   {tools: offeredToRead, effort: effortMedium},
	rolePullRequest: {tools: []string{"Bash"}, effort: effortLow},
	roleDoctor:      {effort: effortLow},
}

// settingsOf returns the settings of role.
func settingsOf(role string) (roleSettings, error) {
	r, ok := roleTable[role]
	if !ok {
		return roleSettings{}, fmt.Errorf("bfc has no settings for the role %q", role)
	}
	return r, nil
}

// equip gives t the tools and the effort of the role. An effort that the
// preset names itself stays, as that of a wake of the First mate.
func (r roleSettings) equip(t agent.Task) agent.Task {
	t.Tools = slices.Clone(r.tools)
	if len(t.Tools) == 0 {
		t.Tools = agent.NoTools
	}
	if t.Effort == "" {
		t.Effort = r.effort
	}
	return t
}
