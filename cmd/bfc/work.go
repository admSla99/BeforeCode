package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/oklog/ulid/v2"
	"github.com/spf13/cobra"

	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/index"
	"github.com/admSla99/BeforeCode/internal/store"
)

// doneShown is how long bfc work shows a plan after its done.
const doneShown = 7 * 24 * time.Hour

func newWorkCmd() *cobra.Command {
	var asJSON, local bool
	cmd := &cobra.Command{
		Use:   "work",
		Short: "Show what is worked on, what waits and for whom, over all plans",
		Long: `Show the work of every plan that is not closed, newest activity first, and of
the plans done in the last 7 days. An approved or in-progress plan has a Plan
phase: what goes on or what it waits for, whom it waits for and the command
that takes it on. Each Task has its state, its holder, since when, and the
Tasks it waits for; after the Tasks come the Change review and the pull
request once they began.

What the runner does is known only in the clone it runs in. The pull requests
of a plan whose Tasks are all completed are read with gh; --local leaves gh
out and reads only this clone.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := openPlans(cmd, forReading)
			if err != nil {
				return err
			}
			out, err := gatherPlanWork(cmd.Context(), s, extraEnv(cmd), local)
			if err != nil {
				return err
			}
			if asJSON {
				enc := json.NewEncoder(cmd.OutOrStdout())
				enc.SetIndent("", "  ")
				return enc.Encode(out)
			}
			return printWork(cmd.OutOrStdout(), out)
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "print JSON for scripts and agents")
	cmd.Flags().BoolVar(&local, "local", false, "leave gh out: read only this clone")
	return cmd
}

// workJSON is the --json shape of bfc work, documented in docs/design.md.
type workJSON struct {
	// Viewer is the git author of the clone.
	Viewer core.Person    `json:"viewer"`
	Plans  []workPlanJSON `json:"plans"`
}

type workPlanJSON struct {
	ID           string      `json:"id"`
	ShortID      string      `json:"short_id"`
	Title        string      `json:"title"`
	State        core.State  `json:"state"`
	Author       core.Person `json:"author"`
	LastActivity string      `json:"last_activity"`
	// Phase is null for a plan that is neither approved nor in progress.
	Phase *workPhaseJSON `json:"phase"`
	Tasks []workTaskJSON `json:"tasks"`
	Steps []workStepJSON `json:"steps"`
}

type workPhaseJSON struct {
	Name    core.PhaseName `json:"name"`
	Message string         `json:"message"`
	WaitsOn []core.Person  `json:"waits_on"`
	Command string         `json:"command"`
}

type workTaskJSON struct {
	taskJSON
	// Since is the time of the Event that gave the Task its state, null for
	// an open Task, which has none.
	Since    *string  `json:"since"`
	WaitsFor []string `json:"waits_for"`
	// Stuck says that its Crewmate in this clone waits for the First mate.
	Stuck bool `json:"stuck,omitempty"`
	// AtLimit is what its Crewmate in this clone cost of its limit when it was
	// used up, such as "$5.02 of $5.00".
	AtLimit string `json:"at_limit,omitempty"`
	// Queued says why its Crewmate in this clone waits to start.
	Queued *crewWait `json:"queued,omitempty"`
}

type workStepJSON struct {
	Step    string         `json:"step"`
	State   core.StepState `json:"state"`
	Round   int            `json:"round,omitempty"`
	Verdict string         `json:"verdict,omitempty"`
	Number  int            `json:"number,omitempty"`
}

// workFiles are the append-only files of a plan that its phase comes from.
type workFiles struct {
	planBlob string
	files    map[string][]planFile // by directory: events, messages, …
}

// workDirs are the directories of a plan that workFiles has.
var workDirs = []string{"events", "messages", "handoff", "checks", "reviews"}

// readWorkFiles reads the files of all plans at once. The Desktop app asks
// every few seconds, and starting git for each plan is slow on Windows.
func readWorkFiles(ctx context.Context, s *store.Store, plans []index.Plan) (map[ulid.ULID]workFiles, error) {
	out := map[ulid.ULID]workFiles{}
	if len(plans) == 0 {
		return out, nil
	}
	for _, p := range plans {
		out[p.ID] = workFiles{files: map[string][]planFile{}}
	}
	tip, err := s.Tip(ctx)
	if err != nil {
		return nil, err
	}
	entries, err := s.EntriesBeneath(ctx, tip, core.PlansDir)
	if err != nil {
		return nil, err
	}
	type found struct {
		plan ulid.ULID
		dir  string
		file ulid.ULID
		oid  string
	}
	var all []found
	var oids []string
	for _, e := range entries {
		parts := strings.Split(e.Name, "/")
		plan, err := ulid.ParseStrict(parts[0])
		wf, wanted := out[plan]
		if err != nil || !wanted || e.Dir {
			continue
		}
		if len(parts) == 2 && parts[1] == "plan.md" {
			wf.planBlob = e.ID
			out[plan] = wf
		}
		if len(parts) != 3 || !slices.Contains(workDirs, parts[1]) {
			continue
		}
		ext := ".md"
		if parts[1] == "events" {
			ext = ".yaml"
		}
		name, ok := strings.CutSuffix(parts[2], ext)
		file, err := ulid.ParseStrict(name)
		if !ok || err != nil {
			continue
		}
		all, oids = append(all, found{plan, parts[1], file, e.ID}), append(oids, e.ID)
	}
	content, err := s.Blobs(ctx, oids)
	if err != nil {
		return nil, err
	}
	for _, f := range all {
		files := out[f.plan].files
		files[f.dir] = append(files[f.dir], planFile{id: f.file, data: content[f.oid]})
	}
	return out, nil
}

// parsed returns the files that parse; bfc doctor reports the others.
func parsed[T any](files []planFile, parse func(ulid.ULID, []byte) (T, error)) []T {
	var out []T
	for _, f := range files {
		if v, err := parse(f.id, f.data); err == nil {
			out = append(out, v)
		}
	}
	return out
}

// gatherPlanWork reads the work of the plans bfc work shows. local leaves gh
// out.
func gatherPlanWork(ctx context.Context, s *store.Store, env []string, local bool) (workJSON, error) {
	me, err := currentUser(ctx, s)
	if err != nil {
		return workJSON{}, err
	}
	views, err := loadPlansWithDocuments(ctx, s)
	if err != nil {
		return workJSON{}, err
	}
	d, err := runDirOf(ctx, s)
	if err != nil {
		return workJSON{}, err
	}
	since := time.Now().Add(-doneShown)
	shown := shownPlans(views, since)
	files, err := readWorkFiles(ctx, s, shown)
	if err != nil {
		return workJSON{}, err
	}
	out := workJSON{Viewer: me, Plans: []workPlanJSON{}}
	inputs := make([]core.PhaseInput, 0, len(shown))
	kept := make([]index.Plan, 0, len(shown))
	runner := runnerViews(d, shown)
	for _, v := range shown {
		f := files[v.ID]
		events := parsed(f.files["events"], core.ParseEvent)
		if doneBefore(v, events, f.planBlob, since) {
			continue
		}
		msgs := parsed(f.files["messages"], core.ParseMessage)
		checks := slices.DeleteFunc(parsed(f.files["checks"], core.ParseCheck), func(c core.Check) bool { return c.Plan != v.ID })
		in := core.PhaseInput{
			Status: v.Status, Plan: v.Plan,
			Since:    core.TaskSince(v.ID, events, f.planBlob),
			Handoffs: parsed(f.files["handoff"], core.ParseHandoff), Messages: msgs,
			Checks:  core.PullRequestChecks(checks, f.planBlob, msgs),
			Reviews: parsed(f.files["reviews"], core.ParseChangeReview),
			Runner:  runner[v.ID],
		}
		kept, inputs = append(kept, v), append(inputs, in)
	}
	readWorkPullRequests(ctx, s, env, local, views, kept, inputs)
	for i, v := range kept {
		out.Plans = append(out.Plans, toWorkPlanJSON(v, inputs[i]))
	}
	return out, nil
}

// shownPlans leaves out the plans bfc work does not show, as far as the plan
// itself says; doneBefore says it of the done plans that are left.
func shownPlans(views []index.Plan, since time.Time) []index.Plan {
	return slices.DeleteFunc(slices.Clone(views), func(v index.Plan) bool {
		switch v.Status.State {
		case core.StateClosed, core.StateInvalid:
			return true
		case core.StateDone:
			return v.LastActivity.Before(since) // its done is not newer
		}
		return false
	})
}

// doneBefore reports whether v is done, since before the given time.
func doneBefore(v index.Plan, events []core.Event, planBlob string, since time.Time) bool {
	return v.Status.State == core.StateDone && !doneAt(v.ID, events, planBlob).After(since)
}

// doneAt is the time of the done Event that counts, the zero time without
// one.
func doneAt(plan ulid.ULID, events []core.Event, planBlob string) time.Time {
	skipped := core.SkippedEvents(plan, events, planBlob)
	for _, e := range events {
		if e.Type == core.Done && !slices.Contains(skipped, e.ID) {
			return e.At
		}
	}
	return time.Time{}
}

// readWorkPullRequests fills the pull requests of the plans: those a done
// plan was finished for, and through gh those of the plans in progress whose
// Tasks are all completed. No other plan starts gh. One gh pr list serves
// every plan; a plan it does not find is looked up alone, because the list
// leaves out old pull requests.
func readWorkPullRequests(ctx context.Context, s *store.Store, env []string, local bool, all, plans []index.Plan, inputs []core.PhaseInput) {
	var ask []int
	for i, v := range plans {
		if v.Status.State == core.StateDone {
			for _, n := range v.Status.MergedPRs {
				inputs[i].PullRequests = append(inputs[i].PullRequests, core.PullRequest{Number: n, State: core.PullRequestMerged})
			}
			continue
		}
		tasks := core.TaskViews(v.Status, v.Plan)
		if core.HasWork(v.Status.State) && len(tasks) > 0 && !slices.ContainsFunc(tasks, func(t core.TaskView) bool { return t.State != core.TaskCompleted }) {
			ask = append(ask, i)
		}
	}
	if len(ask) == 0 {
		return
	}
	unread := func(err error) {
		for _, i := range ask {
			inputs[i].PullRequestsUnread = err.Error()
		}
	}
	if local {
		unread(errors.New("--local leaves gh out"))
		return
	}
	g, err := ghFromEnv(env, s)
	if err != nil {
		unread(err)
		return
	}
	_, handles := planHandles(all)
	byPlan, err := repoPullRequests(ctx, g, handles)
	if err != nil {
		unread(err)
		return
	}
	for _, i := range ask {
		prs := byPlan[plans[i].ID]
		if len(core.MergeState(prs).Counted) == 0 {
			if prs, err = planPullRequests(ctx, g, s, plans[i], handles); err != nil {
				inputs[i].PullRequestsUnread = err.Error()
				continue
			}
		}
		inputs[i].PullRequests = prs
	}
}

// runnerViews is what the runner of d says of each plan. A clone without
// the runner's files has a zero view of every plan.
func runnerViews(d runDir, plans []index.Plan) map[ulid.ULID]core.RunnerView {
	read := func() map[ulid.ULID]core.RunnerView {
		// The lock comes first: a runner that ends between the two reads has
		// written its last state by then.
		rec, alive, _ := d.readLock(staleAfter)
		queued, waiting := d.queued(), d.waiting()
		out := map[ulid.ULID]core.RunnerView{}
		for _, v := range plans {
			r := core.RunnerView{Alive: alive, Started: rec.Started, Queued: slices.Contains(queued, v.ShortID), Claims: map[string]bool{}, Stopped: map[string]string{}, AtLimit: map[string]string{}, Stuck: map[string]string{}, Waiting: map[string]core.CrewWait{}}
			if st, ok := d.readState(v.ShortID); ok {
				r.State, r.Step, r.Message, r.At = st.State, st.Step, st.Message, st.At
			}
			for id, ts := range v.Status.Tasks {
				if _, ours := d.ours(v, id); ours && ts.State == core.TaskClaimed {
					r.Claims[id] = true
				}
				if by, ok := d.stopped(v, id); ok {
					r.Stopped[id] = senderName(by.By)
					if by.By == byLimit {
						r.AtLimit[id] = by.Cost
					}
				}
				if rep, ok := d.stuck(v, id); ok {
					r.Stuck[id] = firstLine(rep.Text)
				}
			}
			for _, t := range core.TaskViews(v.Status, v.Plan) {
				_, stopped := r.Stopped[t.ID]
				_, stuck := r.Stuck[t.ID]
				if w, ok := d.queuedTask(waiting, v, t.ID); ok && !stopped && !stuck {
					r.Waiting[t.ID] = w.core()
				}
			}
			for _, step := range []string{core.StepChangeReview, core.StepPullRequest} {
				if w, ok := waiting[v.ShortID+"/"+step]; ok {
					r.Waiting[step] = w.core()
				}
			}
			out[v.ID] = r
		}
		return out
	}
	out := read()
	for _, r := range out {
		if r.State == runRunning && !r.Works() {
			// Either the runner died, or one started between the two reads.
			return read()
		}
	}
	return out
}

func toWorkPlanJSON(v index.Plan, in core.PhaseInput) workPlanJSON {
	out := workPlanJSON{
		ID: v.ID.String(), ShortID: v.ShortID, Title: v.Title, State: v.Status.State, Author: v.Status.Author,
		LastActivity: v.LastActivity.UTC().Format(time.RFC3339), Tasks: []workTaskJSON{}, Steps: []workStepJSON{},
	}
	if p, ok := core.PhaseOf(in); ok {
		out.Phase = &workPhaseJSON{Name: p.Name, Message: p.Message, WaitsOn: append([]core.Person{}, p.WaitsOn...), Command: p.Command}
	}
	for _, t := range core.TaskViews(v.Status, v.Plan) {
		j := workTaskJSON{taskJSON: toTaskJSON(t), WaitsFor: append([]string{}, t.Unfinished(v.Status)...)}
		if at, ok := in.Since[t.ID]; ok {
			since := at.UTC().Format(time.RFC3339)
			j.Since = &since
		}
		_, j.Stuck = in.Runner.Stuck[t.ID]
		j.AtLimit = in.Runner.AtLimit[t.ID]
		if w, ok := in.Runner.Waiting[t.ID]; ok {
			j.Queued = &crewWait{Reason: w.Reason, Since: w.Since, Reset: w.Reset}
		}
		out.Tasks = append(out.Tasks, j)
	}
	for _, st := range core.StepsOf(in) {
		out.Steps = append(out.Steps, workStepJSON{Step: st.Name, State: st.State, Round: st.Round, Verdict: st.Verdict, Number: st.Number})
	}
	return out
}

// printWork prints the plans as text: each with its phase, its Tasks and its
// steps.
func printWork(w io.Writer, in workJSON) error {
	if len(in.Plans) == 0 {
		_, err := fmt.Fprintln(w, "No plans to work on.")
		return err
	}
	for i, p := range in.Plans {
		if i > 0 {
			_, _ = fmt.Fprintln(w)
		}
		head := string(p.State)
		if p.Phase != nil {
			head += ", " + string(p.Phase.Name)
		}
		_, _ = fmt.Fprintf(w, "%s  %s (%s)\n", p.ShortID, p.Title, head)
		if p.Phase != nil {
			_, _ = fmt.Fprintf(w, "  %s\n", p.Phase.Message)
			if len(p.Phase.WaitsOn) > 0 {
				var who []string
				for _, a := range p.Phase.WaitsOn {
					who = append(who, a.Email)
				}
				_, _ = fmt.Fprintf(w, "  Waits for %s\n", strings.Join(who, ", "))
			}
			if p.Phase.Command != "" {
				_, _ = fmt.Fprintf(w, "  Run %s\n", p.Phase.Command)
			}
		}
		tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
		for _, t := range p.Tasks {
			_, _ = fmt.Fprintf(tw, "  %s\t%s\t%s\t%s\n", t.ID, t.State, taskNote(p.ShortID, t), firstLine(t.Text))
		}
		for _, st := range p.Steps {
			_, _ = fmt.Fprintf(tw, "  %s\t%s\t%s\t\n", st.Step, st.State, stepNote(st))
		}
		if err := tw.Flush(); err != nil {
			return err
		}
	}
	return nil
}

// taskNote says who holds the Task of the plan short and since when, and what it
// or its stuck Crewmate waits for.
func taskNote(short string, t workTaskJSON) string {
	var out []string
	if t.Holder != nil {
		who := t.Holder.Email
		if t.Agent != "" {
			who += " (" + t.Agent + ")"
		}
		out = append(out, who)
	}
	if t.Since != nil {
		if at, err := time.Parse(time.RFC3339, *t.Since); err == nil {
			out = append(out, "since "+formatTime(at))
		}
	}
	if len(t.WaitsFor) > 0 {
		out = append(out, "waits for "+strings.Join(t.WaitsFor, ", "))
	}
	if t.Queued != nil {
		out = append(out, "queued, "+t.Queued.text())
	}
	if t.Stuck {
		out = append(out, "stuck, waits for the First mate; "+steerCommand(short, t.ID)+" says something to it")
	}
	if t.AtLimit != "" {
		out = append(out, "at its cost limit ("+t.AtLimit+"); "+allowCommand(short+"/"+t.ID)+" allows more")
	}
	return orDash(strings.Join(out, ", "))
}

func stepNote(st workStepJSON) string {
	var out []string
	if st.Round > 0 {
		out = append(out, fmt.Sprintf("round %d", st.Round))
	}
	if st.Verdict != "" {
		out = append(out, st.Verdict)
	}
	if st.Number > 0 {
		out = append(out, fmt.Sprintf("#%d", st.Number))
	}
	return orDash(strings.Join(out, ", "))
}
