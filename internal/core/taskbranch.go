package core

import (
	"regexp"
	"strings"
)

// taskBranchSuffix ends the branch of a Task's worktree (ADR 0036).
var taskBranchSuffix = regexp.MustCompile(`--(T-[0-9]+)$`)

// TaskBranchName returns the branch of the worktree of a Task:
// "<plan branch>--T-<n>" (ADR 0036).
func TaskBranchName(planBranch, task string) string {
	return planBranch + "--" + task
}

// SplitTaskBranch splits a Task's branch into the plan branch and the Task
// ID; ok is false for any other branch.
func SplitTaskBranch(branch string) (planBranch, task string, ok bool) {
	m := taskBranchSuffix.FindStringSubmatchIndex(branch)
	if m == nil || m[0] == 0 {
		return "", "", false
	}
	return branch[:m[0]], strings.ToUpper(branch[m[2]:m[3]]), true
}
