package doctor

import "context"

// Questions is what bfc knows of the Crewmates for a question of this clone
// (ADR 0060).
type Questions struct {
	// Unfinished has a line for each that nobody went on with for long.
	Unfinished []string
	// Orphans are the worktrees that belong to none.
	Orphans []string
}

// checkQuestions reports the Crewmates for a question that wait for somebody,
// and worktrees that bfc made for one that it does not know any more. It
// removes nothing: their changes would be lost.
func checkQuestions(ctx context.Context, e *env) Result {
	if e.s == nil || e.self.Questions == nil {
		return skip("needs a git repository")
	}
	q, err := e.self.Questions(ctx, e.s)
	if err != nil {
		return fail("check the repository with git worktree list", "cannot read the crewmates for a question: %s", firstLine(err))
	}
	if len(q.Unfinished)+len(q.Orphans) == 0 {
		return pass("no unfinished crewmate for a question and no worktree without one")
	}
	r := warn("%d unfinished crewmate(s) for a question without activity for 7 days, %d worktree(s) without a crewmate", len(q.Unfinished), len(q.Orphans))
	r.Items = append(q.Unfinished, q.Orphans...)
	return r
}
