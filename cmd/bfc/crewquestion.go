package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"

	"github.com/admSla99/BeforeCode/internal/agent"
	"github.com/admSla99/BeforeCode/internal/doctor"
	"github.com/admSla99/BeforeCode/internal/store"
)

// This file is the Crewmate for a question (issue #326, ADR 0060): it has no
// plan and no Claim. Its files lie where those of a Task would, for the pair
// (questionDir, ID) instead of (Short ID, Task), so that its words, stop,
// reports, cost and log work as for a Task. Beside them:
//
//	crew/<ID>.json           its record, with the question
//	crew/<ID>.answered.json  the report of one that answered and waits for more
//	crew/<ID>.run/lock       the process that works on it; its mtime is its heartbeat
//	crew/crewmates.log       what these processes print
//
// The process of a turn is in crewwork.go.

// questionDir stands for the Short ID in the files of the runner and in the
// BFC_RUN of a session.
const questionDir = store.CrewWorktreesDir

// The states that only a Crewmate for a question has.
const (
	crewAnswered = "answered" // it answered; words ask further
	crewClosed   = "closed"   // its worktree is gone, its reports stay
)

// closeAfter is how long an answered Crewmate stays open without activity
// (the maintainer, 2026-12-25), and after how long bfc doctor names one that is
// not finished.
const closeAfter = 7 * 24 * time.Hour

// crewQuestion is what the record of a Crewmate for a question has beside that of
// a Task.
type crewQuestion struct {
	Goal string `json:"goal"`
	// Words are those with which the developer asked.
	Words string `json:"words"`
	// Plan is the Short ID of the plan it is about, "" for none.
	Plan string `json:"plan,omitempty"`
	// Closed is when it was closed: its worktree is removed from then on.
	Closed *time.Time `json:"closed,omitempty"`
}

// crewName is the ID of the Crewmate with the files (short, task).
func crewName(short, task string) string {
	if short == questionDir {
		return task
	}
	return short + "/" + task
}

var taskCrewID = regexp.MustCompile(`^(bfc-[0-9a-z]+)/(T-[0-9]+)$`)

// parseCrewID returns the pair of the files of the Crewmate id. It keeps any
// other name out of their paths.
func parseCrewID(id string) (short, task string, err error) {
	if store.IsCrewID(id) {
		return questionDir, id, nil
	}
	if m := taskCrewID.FindStringSubmatch(id); m != nil {
		return m[1], m[2], nil
	}
	return "", "", fmt.Errorf("%q is not the ID of a crewmate, such as bfc-5v7x/T-2 or crew-7k2m; `%s` lists them", id, crewCommand)
}

func (d runDir) answeredMark(short, task string) string {
	return d.taskFile(short, task, ".answered.json")
}

// questionRun holds the lock of the process that works on the question.
func (d runDir) questionRun(id string) runDir { return runDir(d.taskFile(questionDir, id, ".run")) }

// questionIDs are the Crewmates for a question of the clone, open and closed.
func (d runDir) questionIDs() []string {
	entries, _ := os.ReadDir(d.plan(questionDir))
	var out []string
	for _, e := range entries {
		if id, ok := strings.CutSuffix(e.Name(), ".json"); ok && store.IsCrewID(id) {
			out = append(out, id)
		}
	}
	return out
}

// readQuestion returns the record of the Crewmate, false when it is none for a
// question.
func (d runDir) readQuestion(id string) (taskRecord, bool) {
	rec, ok := d.readRecord(questionDir, id)
	return rec, ok && rec.Question != nil
}

// questionJSON is one Crewmate for a question in bfc crew status and bfc crew
// show, documented in docs/design.md. What is not known is null.
type questionJSON struct {
	ID    string `json:"id"` // crew-<4 characters>
	Goal  string `json:"goal"`
	Words string `json:"words"`
	// Plan is the Short ID of the plan it is about.
	Plan         *string         `json:"plan"`
	State        string          `json:"state"`
	StoppedBy    *string         `json:"stopped_by"` // developer, firstmate, limit or spend
	Wait         *crewWait       `json:"wait,omitempty"`
	Model        *string         `json:"model"`
	Start        time.Time       `json:"start"`
	Closed       *time.Time      `json:"closed"`
	LastActivity time.Time       `json:"last_activity"`
	Quiet        bool            `json:"quiet"`
	LastReport   *string         `json:"last_report"`
	Report       *crewReportJSON `json:"report"`
	Cost         crewCostJSON    `json:"cost"`
	LastEntry    *crewEntryJSON  `json:"last_entry"`
}

// questionShowJSON is the --json shape of bfc crew show.
type questionShowJSON struct {
	questionJSON
	// Worktree is where it works, null once it is closed.
	Worktree *string `json:"worktree"`
	// Reports are all its reports, oldest first.
	Reports []crewReport `json:"reports"`
}

// questionState says what the Crewmate does. One whose process has not begun
// yet works too.
func (d runDir) questionState(id string, rec taskRecord, now time.Time) (state string, st crewStop) {
	if rec.Question.Closed != nil {
		return crewClosed, st
	}
	if st, ok := readStop(d.mark(questionDir, id)); ok {
		return crewStopped, st
	}
	if isFile(d.stuckMark(questionDir, id)) {
		return crewStuck, st
	}
	if isFile(d.answeredMark(questionDir, id)) {
		return crewAnswered, st
	}
	if _, waits := d.waiting()[id]; waits {
		return crewQueued, st
	}
	if _, alive, _ := d.questionRun(id).readLock(staleAfter); alive {
		return crewWorking, st
	}
	if info, err := os.Stat(d.wake(questionDir, id)); err == nil && now.Sub(info.ModTime()) < staleAfter {
		return crewWorking, st
	}
	return crewInterrupted, st
}

// questionOf reads the Crewmate id at the time now, with the limit limit.
func (d runDir) questionOf(id string, now time.Time, limit float64) (q questionJSON, ok bool, err error) {
	rec, ok := d.readQuestion(id)
	if !ok {
		return q, false, nil
	}
	q = questionJSON{ID: id, Goal: rec.Question.Goal, Words: rec.Question.Words, Start: *crewTime(rec.Claimed), LastActivity: rec.Claimed}
	if rec.Question.Plan != "" {
		q.Plan = &rec.Question.Plan
	}
	if rec.Model != "" {
		q.Model = &rec.Model
	}
	state, st := d.questionState(id, rec, now)
	if q.State = state; state == crewStopped {
		q.StoppedBy = &st.By
	}
	if wait, ok := d.waiting()[id]; ok && state == crewQueued {
		q.Wait = &wait
	}
	if rec.Question.Closed != nil {
		q.Closed = crewTime(*rec.Question.Closed)
		q.LastActivity = latest(q.LastActivity, *rec.Question.Closed)
	}
	cost, _ := d.readCost(questionDir, id)
	q.Cost = crewBudget{crewCost: cost, Max: limit}.json()
	if rep, ok := d.newestReport(questionDir, id); ok {
		line := firstLine(rep.Text)
		q.LastReport, q.Report = &line, &crewReportJSON{ID: rep.ID, Kind: rep.Kind, Sure: rep.Sure}
		q.LastActivity = latest(q.LastActivity, rep.At)
	}
	log := d.taskLog(questionDir, id)
	if info, err := os.Stat(log); err == nil {
		q.LastActivity = latest(q.LastActivity, info.ModTime())
		if state == crewWorking {
			entry, written, err := lastEntry(log)
			if err != nil {
				return q, false, err
			}
			q.LastEntry, q.LastActivity = entry, latest(q.LastActivity, written)
			q.Quiet = now.Sub(q.LastActivity) >= quietAfter
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return q, false, err
	}
	q.LastActivity = *crewTime(q.LastActivity)
	return q, true, nil
}

// gatherQuestions reads the Crewmates for a question of the clone, oldest
// first; the closed ones only with closed.
func gatherQuestions(ctx context.Context, s *store.Store, now time.Time, closed bool) ([]questionJSON, error) {
	out := []questionJSON{}
	d, err := runDirOf(ctx, s)
	if err != nil {
		return nil, err
	}
	ids := d.questionIDs()
	if len(ids) == 0 {
		return out, nil
	}
	limit, _ := maxCrewCost(ctx, s) // see gatherCrewAndPlans
	for _, id := range ids {
		// Closed ones only grow in number, and this runs every few seconds.
		if rec, ok := d.readQuestion(id); !ok || !closed && rec.Question.Closed != nil {
			continue
		}
		q, ok, err := d.questionOf(id, now, limit)
		if err != nil {
			return nil, err
		}
		if ok {
			out = append(out, q)
		}
	}
	slices.SortStableFunc(out, func(a, b questionJSON) int { return a.Start.Compare(b.Start) })
	return out, nil
}

// target is the Crewmate for the commands that say something to it.
func (q questionJSON) target() crewmateJSON {
	return crewmateJSON{ID: q.ID, ShortID: questionDir, Task: q.ID, Text: q.Goal, State: q.State, StoppedBy: q.StoppedBy, Wait: q.Wait, Cost: q.Cost}
}

func printQuestions(w io.Writer, all []questionJSON) error {
	if len(all) == 0 {
		return nil
	}
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	for _, q := range all {
		note := "last activity " + formatTime(q.LastActivity)
		switch {
		case q.State == crewClosed:
			note = "bfc crew show " + q.ID + " has its reports"
		case q.Wait != nil:
			note = q.Wait.text() + " since " + formatTime(q.Wait.Since)
		case q.Quiet:
			note = "quiet since " + formatTime(q.LastActivity)
		case q.StoppedBy != nil:
			note = "by " + senderName(*q.StoppedBy)
			if *q.StoppedBy == byLimit {
				note += "; " + allowCommand(q.ID) + " allows more"
			}
		case q.State == crewAnswered && q.Report != nil && q.Report.Sure != "":
			note = "how sure: " + q.Report.Sure
		}
		if cost := q.Cost.text(); cost != "" {
			note += ", cost " + cost
		}
		_, _ = fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", q.ID, q.State, note, q.Goal)
		if q.LastReport != nil {
			_, _ = fmt.Fprintf(tw, "\t\t\t%s\n", *q.LastReport)
		}
	}
	return tw.Flush()
}

func newCrewSpawnCmd() *cobra.Command {
	var q crewQuestion
	var asJSON bool
	cmd := &cobra.Command{
		Use:   `spawn --goal "<one sentence>" --words "<the developer's words>" [--plan <id>]`,
		Short: "Start a crewmate that answers a question and changes nothing",
		Long: `Starts a crewmate for one question about the project, such as why CI fails or
whether a package can go. It needs no plan, because it changes nothing: it
works in a worktree of its own at the newest commit of the default branch, or
of the branch of --plan, and nothing leaves it. What matters is in its report.

It prints the ID and returns; the crewmate goes on in the background. bfc crew
status lists it, bfc crew show has its reports and bfc crew steer asks further.
An answered one closes by itself after 7 days without activity.

It is for the developer and their First mate: it refuses to run in any other
agent.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			id, limit, err := spawnQuestion(cmd, q)
			if err != nil {
				return fmt.Errorf("bfc crew spawn: %w", err)
			}
			if asJSON {
				out := steerJSON{ID: id, State: steerStarting, Message: id + " works on it in the background; bfc crew show " + id + " has what it finds."}
				if limit != "" {
					out.State, out.Message = steerWaiting, limit
				}
				return printIndented(cmd.OutOrStdout(), out)
			}
			if limit != "" {
				warn(cmd.ErrOrStderr(), errors.New(limit))
			}
			_, err = fmt.Fprintln(cmd.OutOrStdout(), id)
			return err
		},
	}
	cmd.Flags().StringVar(&q.Goal, "goal", "", "what it finds out, in one sentence")
	cmd.Flags().StringVar(&q.Words, "words", "", "the words with which the developer asked")
	cmd.Flags().StringVar(&q.Plan, "plan", "", "the plan the question is about: it then starts from the plan's branch")
	cmd.Flags().BoolVar(&asJSON, "json", false, "print JSON for scripts and agents")
	return cmd
}

// spawnQuestion starts a Crewmate for the question and returns its ID, and that
// it waits at the limit of the subscription when it does.
func spawnQuestion(cmd *cobra.Command, q crewQuestion) (id, limit string, err error) {
	ctx := cmd.Context()
	from, err := crewSender(cmd)
	if err != nil {
		return "", "", err
	}
	q.Goal, q.Words = strings.TrimSpace(q.Goal), strings.TrimSpace(q.Words)
	switch {
	case q.Goal == "":
		return "", "", errors.New("--goal is missing: say in one sentence what the crewmate finds out")
	case strings.ContainsAny(q.Goal, "\r\n"):
		return "", "", errors.New("--goal must be one line: one crewmate has one question")
	case q.Words == "":
		return "", "", errors.New("--words is missing: the words with which the developer asked")
	}
	s, err := openPlans(cmd, forReading)
	if err != nil {
		return "", "", err
	}
	if from == fromFirstmate {
		if err := checkSpawnWords(ctx, s, q.Words); err != nil {
			return "", "", err
		}
	}
	if q.Plan != "" {
		v, err := resolvePlan(ctx, s, q.Plan)
		if err != nil {
			return "", "", err
		}
		q.Plan = v.ShortID
	}
	if _, err := maxCrewCost(ctx, s); err != nil {
		return "", "", err
	}
	_, model, err := claudeSettings(s)
	if err != nil {
		return "", "", err
	}
	d, err := runDirOf(ctx, s)
	if err != nil {
		return "", "", err
	}
	for _, line := range closeOldQuestions(ctx, s, d, time.Now()) {
		warn(cmd.ErrOrStderr(), errors.New(line))
	}
	id, err = d.newQuestion(q, model)
	if err != nil {
		return "", "", err
	}
	if err := startQuestion(cmd, d, id); err != nil {
		_ = os.Remove(d.wake(questionDir, id))
		_ = os.Remove(d.taskRecord(questionDir, id))
		return "", "", err
	}
	return id, d.limitLine(id), nil
}

// newQuestion writes the record of a new Crewmate and asks for its process.
func (d runDir) newQuestion(q crewQuestion, model string) (string, error) {
	if err := os.MkdirAll(d.plan(questionDir), 0o755); err != nil {
		return "", err
	}
	for range 100 {
		id := newCrewID()
		// The place of the lock is taken once, so that two calls never get one ID.
		if err := os.Mkdir(string(d.questionRun(id)), 0o755); errors.Is(err, os.ErrExist) {
			continue
		} else if err != nil {
			return "", err
		}
		if err := d.writeRecord(questionDir, id, taskRecord{Claimed: time.Now().UTC(), Model: model, Question: &q}); err != nil {
			return "", err
		}
		return id, os.WriteFile(d.wake(questionDir, id), nil, 0o600)
	}
	return "", errors.New("no free ID for a crewmate; close some with bfc crew close")
}

// newCrewID returns a random ID. Its letters leave out those that look alike.
func newCrewID() string {
	const letters = "23456789abcdefghjkmnpqrstuvwxyz"
	var b [4]byte
	_, _ = rand.Read(b[:])
	for i := range b {
		b[i] = letters[int(b[i])%len(letters)]
	}
	return "crew-" + string(b[:])
}

// startQuestion starts the process of the Crewmate, which outlives this one.
func startQuestion(cmd *cobra.Command, d runDir, id string) error {
	if err := spawnDetached(cmd, d, filepath.Join(d.plan(questionDir), "crewmates.log"), "crew", "work", id); err != nil {
		return fmt.Errorf("starting the crewmate: %w", err)
	}
	return nil
}

func newCrewShowCmd() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "show <crew-ID>",
		Short: "Print a crewmate for a question with every report it wrote",
		Long: `Prints a crewmate that bfc crew spawn started: its question, the developer's
words, its state, what it cost and every report whole. Reports stay after
bfc crew close. bfc crew log has the session.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := openPlans(cmd, forReading)
			if err != nil {
				return err
			}
			d, err := runDirOf(cmd.Context(), s)
			if err != nil {
				return err
			}
			short, id, err := parseCrewID(args[0])
			if err != nil {
				return err
			}
			if short != questionDir {
				return fmt.Errorf("%s works on a Task: bfc show %s has its plan and bfc crew log %s its session", args[0], short, args[0])
			}
			limit, _ := maxCrewCost(cmd.Context(), s)
			q, ok, err := d.questionOf(id, time.Now(), limit)
			if err != nil {
				return err
			}
			if !ok {
				return noCrewmate(id)
			}
			out := questionShowJSON{questionJSON: q, Reports: append([]crewReport{}, d.reports(questionDir, id, "")...)}
			if rec, _ := d.readQuestion(id); rec.Worktree != "" && q.State != crewClosed {
				where := osPath(rec.Worktree)
				out.Worktree = &where
			}
			if asJSON {
				return printIndented(cmd.OutOrStdout(), out)
			}
			return printQuestion(cmd.OutOrStdout(), out)
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "print JSON for scripts and agents")
	return cmd
}

func printQuestion(w io.Writer, q questionShowJSON) error {
	var b strings.Builder
	fmt.Fprintf(&b, "%s  %s\n", q.ID, q.Goal)
	state := q.State
	if q.StoppedBy != nil {
		state += " by " + senderName(*q.StoppedBy)
	}
	if q.Wait != nil {
		state += ", " + q.Wait.text()
	}
	fmt.Fprintf(&b, "State:     %s\n", state)
	if q.Plan != nil {
		fmt.Fprintf(&b, "Plan:      %s\n", *q.Plan)
	}
	if cost := q.Cost.text(); cost != "" {
		fmt.Fprintf(&b, "Cost:      %s\n", cost)
	}
	fmt.Fprintf(&b, "Started:   %s\nActivity:  %s\n", formatTime(q.Start), formatTime(q.LastActivity))
	if q.Worktree != nil {
		fmt.Fprintf(&b, "Worktree:  %s\n", *q.Worktree)
	}
	fmt.Fprintf(&b, "\nThe developer asked:\n  %s\n", strings.ReplaceAll(q.Words, "\n", "\n  "))
	for _, r := range q.Reports {
		sure := ""
		if r.Sure != "" {
			sure = ", how sure: " + r.Sure
		}
		fmt.Fprintf(&b, "\n--- %s%s, %s ---\n%s\n", r.Kind, sure, formatTime(r.At), r.Text)
	}
	if len(q.Reports) == 0 {
		b.WriteString("\nNo report yet.\n")
	}
	_, err := io.WriteString(w, b.String())
	return err
}

func newCrewCloseCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "close <crew-ID>",
		Short: "Close a crewmate for a question: its worktree goes, its reports stay",
		Long: `Closes a crewmate that bfc crew spawn started. Its worktree is removed with
everything in it; its reports, its log and what it cost stay, and bfc crew
show prints them. It takes no words any more. A working one is refused: stop it
first.

It is for the developer and their First mate: it refuses to run in any other
agent.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if _, err := crewSender(cmd); err != nil {
				return fmt.Errorf("bfc crew close: %w", err)
			}
			if !store.IsCrewID(args[0]) {
				return fmt.Errorf("bfc crew close: %q is not the ID of a crewmate for a question, such as crew-7k2m; the crewmate of a Task ends with its Task", args[0])
			}
			s, err := openPlans(cmd, forReading)
			if err != nil {
				return err
			}
			d, err := runDirOf(cmd.Context(), s)
			if err != nil {
				return err
			}
			if _, err := closeQuestion(cmd.Context(), s, d, args[0], nil); err != nil {
				return err
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "%s is closed; its worktree is gone, and bfc crew show %s has its reports.\n", args[0], args[0])
			return err
		},
	}
}

// closeQuestion closes the Crewmate id and removes its worktree. still, when
// not nil, is asked again once nobody else can change the Crewmate, and nothing
// is closed when it says no; done is false then. A worktree that cannot be removed now is left for
// closeOldQuestions; the Crewmate stays closed, because a part of it is gone.
func closeQuestion(ctx context.Context, s *store.Store, d runDir, id string, still func(questionJSON) bool) (done bool, err error) {
	if _, ok := d.readQuestion(id); !ok {
		return false, noCrewmate(id) // before the lock, which is a file too
	}
	kept := false
	err = d.locked(questionDir, id, func() error {
		q, ok, err := d.questionOf(id, time.Now(), 0)
		switch {
		case err != nil:
			return err
		case !ok:
			return noCrewmate(id)
		case still != nil && !still(q):
			kept = true
			return nil
		case q.State == crewWorking:
			return fmt.Errorf("%s works; bfc crew stop %s ends its turn first", id, id)
		case q.State == crewQueued:
			return fmt.Errorf("%s %s; bfc crew stop %s takes it out of the line first", id, q.Wait.text(), id)
		case q.State == crewClosed:
			return nil
		}
		// The process may still end after its last report, and keeps files open.
		for deadline := time.Now().Add(crewLockWait / 2); ; time.Sleep(stopPoll / 4) {
			if _, alive, _ := d.questionRun(id).readLock(staleAfter); !alive {
				break
			}
			if time.Now().After(deadline) {
				return fmt.Errorf("the session of %s has not ended yet; try again", id)
			}
		}
		rec, _ := d.readQuestion(id)
		now := time.Now().UTC()
		rec.Question.Closed = &now
		return d.writeRecord(questionDir, id, rec)
	})
	if err != nil || kept {
		return false, err
	}
	if err := s.RemoveCrewWorktree(ctx, id); err != nil {
		return false, fmt.Errorf("%s is closed, but its worktree is still there: %w; bfc crew close %s or the next bfc sync tries again", id, err, id)
	}
	return true, nil
}

// closeOldQuestions closes each answered Crewmate whose last activity is more
// than closeAfter ago, and removes the worktree of one that was closed before
// and is still there. It returns a line for each. A failure stops nothing.
func closeOldQuestions(ctx context.Context, s *store.Store, d runDir, now time.Time) []string {
	old := func(q questionJSON) bool {
		return q.State == crewAnswered && now.Sub(q.LastActivity) > closeAfter
	}
	var lines []string
	for _, id := range d.questionIDs() {
		rec, ok := d.readQuestion(id)
		if !ok {
			continue
		}
		left := rec.Question.Closed != nil
		if left {
			if _, err := os.Lstat(filepath.FromSlash(rec.Worktree)); rec.Worktree == "" || err != nil {
				continue
			}
		} else if q, ok, err := d.questionOf(id, now, 0); err != nil || !ok || !old(q) {
			continue
		}
		done, err := closeQuestion(ctx, s, d, id, func(q questionJSON) bool { return left || old(q) })
		switch {
		case err != nil:
			lines = append(lines, firstLine(err.Error()))
		case done && left:
			lines = append(lines, "removed the worktree of "+id+", which was closed before.")
		case done:
			lines = append(lines, "closed "+id+" after 7 days without activity; bfc crew show "+id+" has its reports.")
		}
	}
	return lines
}

// checkQuestions is what bfc doctor asks about the Crewmates for a question.
func checkQuestions(ctx context.Context, s *store.Store) (doctor.Questions, error) {
	return questionProblems(ctx, s, time.Now())
}

func questionProblems(ctx context.Context, s *store.Store, now time.Time) (found doctor.Questions, err error) {
	d, err := runDirOf(ctx, s)
	if err != nil {
		return found, err
	}
	all, err := gatherQuestions(ctx, s, now, false)
	if err != nil {
		return found, err
	}
	for _, q := range all {
		if slices.Contains([]string{crewStopped, crewStuck, crewInterrupted}, q.State) && now.Sub(q.LastActivity) > closeAfter {
			found.Unfinished = append(found.Unfinished, fmt.Sprintf("%s is %s since %s: %s; %s goes on with it, bfc crew close %s ends it", q.ID, q.State, formatTime(q.LastActivity), q.Goal, startCommand(q.ID, strings.TrimSpace(orEmpty(q.StoppedBy))), q.ID))
		}
	}
	worktrees, err := s.CrewWorktrees(ctx)
	if err != nil {
		return found, err
	}
	for _, w := range worktrees {
		rec, ok := d.readRecord(questionDir, w.ID)
		switch {
		case !ok:
			found.Orphans = append(found.Orphans, fmt.Sprintf("%s belongs to no crewmate; look at what it holds, then run git worktree remove --force %s", w.Path, w.Path))
		case rec.Question != nil && rec.Question.Closed != nil:
			found.Orphans = append(found.Orphans, fmt.Sprintf("%s is left of %s, which is closed; bfc crew close %s removes it", w.Path, w.ID, w.ID))
		}
	}
	return found, nil
}

func orEmpty(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// questionTask is the preset of the session of a Crewmate for a question.
func questionTask(prompt, id, model, dir string) agent.Task {
	return agent.Task{Prompt: prompt, AllowedTools: questionTools, PermissionMode: implementMode, Model: model, Dir: dir, Env: []string{runMark(questionDir, id)}}
}

// questionReports are the reports that end the turn of a Crewmate for a
// question.
const questionReports = "`bfc crew report answer --sure <high|medium|low>` with the text on stdin in a heredoc (`<<'EOF'`): first the answer in a few sentences, " +
	"then `## Evidence` with the paths, the commands with what they showed and how to reproduce it, and `## Not checked` with what you did not look at, or `none`; " +
	"or `bfc crew report stuck -m <text>` when you cannot find it out: what you tried and what is missing."

// questionPrompt is what a new session of a Crewmate for a question is told.
// where says at what its worktree is.
func questionPrompt(q crewQuestion, where string) string {
	p := "You are a crewmate of BeforeCode. You find out one thing for the developer of this repository and report it; you change nothing in the project.\n\n" +
		"What to find out: " + q.Goal + "\n\nThe developer's own words:\n" + q.Words + "\n\n"
	if q.Plan != "" {
		p += "It is about the plan " + q.Plan + ": `bfc show " + q.Plan + "` prints it.\n\n"
	}
	return p + "Your working directory is a worktree made for this question, " + where + ". It is a laboratory: read, edit, build and run there whatever helps, such as a test that shows the fault. " +
		"bfc removes it later with everything in it, so what matters must be in your report. Work only there. " +
		"Nothing leaves it: a commit, a push, a branch, a comment or pull request on GitHub, and every `bfc` command that writes are refused. When something should change, say what in your answer; the change itself needs a plan.\n\n" +
		"While you work, the developer or the First mate may say something to you; each time the message names its sender. " + wordsRule(questionDir) + "\n\n" +
		"Say only what you saw. Tell apart what you ran or read from what you take to be so. " +
		"End every turn with one report, as its last command: " + questionReports
}
