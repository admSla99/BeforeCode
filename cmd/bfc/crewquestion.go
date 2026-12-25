package main

import (
	"context"
	"fmt"

	"github.com/admSla99/BeforeCode/internal/doctor"
	"github.com/admSla99/BeforeCode/internal/store"
)

// This file is the Crewmate for a question (issue #326, ADR 0060): it has no
// plan and no Claim. Its files lie where those of a Task would, for the pair
// (questionDir, ID) instead of (Short ID, Task).

// questionDir stands for the Short ID in the files of the runner and in the
// BFC_RUN of a session.
const questionDir = store.CrewWorktreesDir

// checkQuestions is what bfc doctor asks about the Crewmates for a question.
func checkQuestions(ctx context.Context, s *store.Store) (doctor.Questions, error) {
	var found doctor.Questions
	d, err := runDirOf(ctx, s)
	if err != nil {
		return found, err
	}
	worktrees, err := s.CrewWorktrees(ctx)
	if err != nil {
		return found, err
	}
	for _, w := range worktrees {
		if _, ok := d.readRecord(questionDir, w.ID); !ok {
			found.Orphans = append(found.Orphans, fmt.Sprintf("%s belongs to no crewmate; look at what it holds, then run git worktree remove --force %s", w.Path, w.Path))
		}
	}
	return found, nil
}
