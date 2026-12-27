package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/spf13/cobra"

	"github.com/admSla99/BeforeCode/internal/agent"
	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/index"
	"github.com/admSla99/BeforeCode/internal/store"
)

// This file is bfc crew (issue #322, ADR 0055): what the Crewmates of this
// clone do. A Crewmate is one Task the runner started; bfc knows it by the
// record and the log the runner keeps (see runstate.go).

// quietAfter is how long the log of a working Crewmate goes without a new
// line before it is marked quiet. The mark stops nothing.
const quietAfter = 20 * time.Minute

// The states of a Crewmate.
const (
	crewQueued      = "queued"      // it waits in the line, see its crewWait
	crewWorking     = "working"     // the runner is alive and holds the Claim
	crewStopped     = "stopped"     // bfc crew stop ended its turn; words start it again
	crewStuck       = "stuck"       // it cannot go on and waits for the First mate; words start it again
	crewInterrupted = "interrupted" // the runner's Claim is held, but no runner works on it
	crewPaused      = "paused"
	crewBlocked     = "blocked"
	crewCompleted   = "completed"
)

// crewCommand names the command that lists the Crewmates, for errors.
const crewCommand = "bfc crew status"

func newCrewCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "crew",
		Short: "Show, steer and stop the crewmates of this clone: one for each Task its runner started, and one for each question",
		Args:  cobra.NoArgs,
	}
	cmd.AddCommand(newCrewStatusCmd(), newCrewLogCmd(), newCrewSteerCmd(), newCrewStopCmd(), newCrewAllowCmd(), newCrewReportCmd(), newCrewSpawnCmd(), newCrewShowCmd(), newCrewCloseCmd(), newCrewResumeCmd(), newCrewWorkCmd())
	return cmd
}

// crewJSON is the --json shape of bfc crew status, documented in
// docs/design.md.
type crewJSON struct {
	Crewmates []crewmateJSON `json:"crewmates"`
	// Finished are the plans that the runner finished.
	Finished []finishedPlanJSON `json:"finished"`
	// Questions are the Crewmates for a question. They stand apart, so that an
	// older Desktop app does not take them for those of Tasks.
	Questions []questionJSON `json:"questions"`
	// Limit says that work waits at the limit of the subscription, null when
	// none does.
	Limit *limitJSON `json:"limit"`
	// Queued are those of both kinds that are Queued. They are in no other
	// list, so that an older Desktop app shows no wrong state for them.
	Queued queuedJSON `json:"queued"`
}

type queuedJSON struct {
	Crewmates []crewmateJSON `json:"crewmates"`
	Questions []questionJSON `json:"questions"`
}

// takeQueued moves what is Queued out of all.
func takeQueued[C any](all []C, state func(C) string) (rest, queued []C) {
	rest, queued = []C{}, []C{}
	for _, c := range all {
		if state(c) == crewQueued {
			queued = append(queued, c)
		} else {
			rest = append(rest, c)
		}
	}
	return rest, queued
}

// finishedPlanJSON is a plan whose Tasks are all merged, after its Change
// review and its pull request, with when the runner finished it.
type finishedPlanJSON struct {
	Plan    string    `json:"plan"`
	ShortID string    `json:"short_id"`
	At      time.Time `json:"at"`
}

// crewReportJSON names the newest report of a Crewmate.
type crewReportJSON struct {
	ID   string `json:"id"`
	Kind string `json:"kind"`
	// Sure is how sure an answer is.
	Sure string `json:"sure,omitempty"`
}

// crewmateJSON is one Crewmate. What is not known is null.
type crewmateJSON struct {
	ID           string     `json:"id"` // <Short ID>/T-<n>
	Plan         string     `json:"plan"`
	ShortID      string     `json:"short_id"`
	Title        string     `json:"title"`
	Task         string     `json:"task"`
	Text         string     `json:"text"`
	State        string     `json:"state"`
	StoppedBy    *string    `json:"stopped_by"` // developer, firstmate, limit or spend
	Wait         *crewWait  `json:"wait,omitempty"`
	Model        *string    `json:"model"`
	Start        *time.Time `json:"start"`
	End          *time.Time `json:"end"`
	LastActivity *time.Time `json:"last_activity"`
	Quiet        bool       `json:"quiet"`
	LastReport   *string    `json:"last_report"`
	// Report is the newest report, nil before the first one.
	Report *crewReportJSON `json:"report"`
	// Cost is what all its sessions cost.
	Cost crewCostJSON `json:"cost"`
	// LastEntry is the last text or tool call of a working Crewmate.
	LastEntry *crewEntryJSON `json:"last_entry"`
}

// crewLogJSON is the --json shape of bfc crew log.
type crewLogJSON struct {
	ID      string          `json:"id"`
	Entries []crewEntryJSON `json:"entries"`
	// Unread are the words that the Crewmate has not read, oldest first.
	Unread []crewWords `json:"unread"`
	Next   int64       `json:"next"`
}

// crewEntryJSON is one line of a session's log. At is null in the lines of an
// older bfc.
type crewEntryJSON struct {
	At     *time.Time      `json:"at"`
	Kind   agent.Kind      `json:"kind"`
	Text   string          `json:"text,omitempty"`
	Tool   string          `json:"tool,omitempty"`
	ToolID string          `json:"tool_id,omitempty"`
	Input  json.RawMessage `json:"input,omitempty"`
	// ID and From are those of words that the Crewmate read.
	ID   string `json:"id,omitempty"`
	From string `json:"from,omitempty"`
}

func newCrewStatusCmd() *cobra.Command {
	var asJSON, all bool
	cmd := &cobra.Command{
		Use:   "status",
		Short: "List the crewmates: what each works on, its state and its last activity",
		Long: `Lists the crewmates of this clone: each Task that its runner started a session
for, of the plans bfc work shows. A crewmate is queued (it waits for room on this
computer and starts by itself, or at the limit of the Claude subscription, and
bfc crew resume starts it), working, stopped (bfc crew stop
ended its turn, or it used up its cost limit or the credits of the account), stuck (it cannot go on and waits for the First mate),
interrupted (its Claim is held and no runner works on it), paused, blocked or
completed. After them come the crewmates for a question (bfc crew spawn), which
are queued, working, stopped, stuck, interrupted or answered; --all lists the closed
ones too. A working one whose session said nothing for 20 minutes is marked quiet; nothing
stops it. It reads only this clone.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := openPlans(cmd, forReading)
			if err != nil {
				return err
			}
			crew, finished, err := gatherCrewAndPlans(cmd.Context(), s, time.Now())
			if err != nil {
				return err
			}
			questions, err := gatherQuestions(cmd.Context(), s, time.Now(), all)
			if err != nil {
				return err
			}
			if asJSON {
				d, err := runDirOf(cmd.Context(), s)
				if err != nil {
					return err
				}
				out := crewJSON{Finished: finished}
				if out.Limit, err = limitOf(cmd.Context(), s, d); err != nil {
					return err
				}
				out.Crewmates, out.Queued.Crewmates = takeQueued(crew, func(c crewmateJSON) string { return c.State })
				out.Questions, out.Queued.Questions = takeQueued(questions, func(q questionJSON) string { return q.State })
				return printIndented(cmd.OutOrStdout(), out)
			}
			if len(crew) > 0 || len(questions) == 0 {
				if err := printCrew(cmd.OutOrStdout(), crew); err != nil {
					return err
				}
			}
			return printQuestions(cmd.OutOrStdout(), questions)
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "print JSON for scripts and agents")
	cmd.Flags().BoolVar(&all, "all", false, "list the closed crewmates for a question too")
	return cmd
}

func newCrewLogCmd() *cobra.Command {
	var asJSON bool
	var after int64
	cmd := &cobra.Command{
		Use:   "log <Short ID>/T-<n> | <crew-ID>",
		Short: "Print the session of a crewmate",
		Long: `Prints the session of a crewmate: its texts, tool calls, results, errors,
what was said to it and the notes of bfc. A long session starts at its last 256 KiB. With --json, next
is the offset to give as --after in the next call, which then prints only what
was written since.`,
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
			if !cmd.Flags().Changed("after") {
				after = -1
			}
			short, task, err := parseCrewID(args[0])
			if err != nil {
				return err
			}
			// Before the log: words that are read in between are in both, not
			// in neither.
			unread := d.unread(short, task)
			entries, next, err := readRunLog(d.taskLog(short, task), after)
			if errors.Is(err, os.ErrNotExist) {
				return fmt.Errorf("this clone has no session log of %s: the log is gone, or no crewmate worked on it here; `%s` lists the crewmates", args[0], crewCommand)
			}
			if err != nil {
				return err
			}
			unread = slices.DeleteFunc(unread, func(m crewWords) bool {
				return slices.ContainsFunc(entries, func(e logLine) bool { return e.ID == m.ID })
			})
			if !asJSON {
				return printCrewLog(cmd.OutOrStdout(), entries, unread)
			}
			out := crewLogJSON{ID: args[0], Entries: []crewEntryJSON{}, Unread: append([]crewWords{}, unread...), Next: next}
			for _, e := range entries {
				out.Entries = append(out.Entries, e.json())
			}
			return printIndented(cmd.OutOrStdout(), out)
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "print JSON for scripts and agents")
	cmd.Flags().Int64Var(&after, "after", 0, "print only what the log has after this byte offset, the next of an earlier call")
	return cmd
}

func printIndented(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// atLimit reports whether the Crewmate is stopped because it used up its cost
// limit.
func (c crewmateJSON) atLimit() bool { return c.StoppedBy != nil && *c.StoppedBy == byLimit }

// gatherCrew reads the Crewmates of the clone at the time now, in the order of
// bfc work.
func gatherCrew(ctx context.Context, s *store.Store, now time.Time) ([]crewmateJSON, error) {
	crew, _, err := gatherCrewAndPlans(ctx, s, now)
	return crew, err
}

// gatherCrewAndPlans is gatherCrew with the plans of these Crewmates that the
// runner finished.
func gatherCrewAndPlans(ctx context.Context, s *store.Store, now time.Time) (crew []crewmateJSON, finished []finishedPlanJSON, err error) {
	crew, finished = []crewmateJSON{}, []finishedPlanJSON{}
	views, err := loadPlansWithDocuments(ctx, s)
	if err != nil {
		return nil, nil, err
	}
	d, err := runDirOf(ctx, s)
	if err != nil {
		return nil, nil, err
	}
	since := now.Add(-doneShown)
	started := d.stateShorts()
	shown := slices.DeleteFunc(shownPlans(views, since), func(v index.Plan) bool { return !slices.Contains(started, v.ShortID) })
	files, err := readWorkFiles(ctx, s, shown)
	if err != nil {
		return nil, nil, err
	}
	runner, waiting := runnerViews(d, shown), d.waiting()
	// Without the developer's file the limit is not known; what starts a
	// Crewmate says so (budgetOf).
	limit, _ := maxCrewCost(ctx, s)
	for _, v := range shown {
		f := files[v.ID]
		events := parsed(f.files["events"], core.ParseEvent)
		if doneBefore(v, events, f.planBlob, since) {
			continue
		}
		if at, ok := d.finished(v.ShortID); ok {
			finished = append(finished, finishedPlanJSON{Plan: v.ID.String(), ShortID: v.ShortID, At: *crewTime(at)})
		}
		in := crewPlan{
			Plan: v, now: now, dir: d, runner: runner[v.ID], waiting: waiting, events: events, limit: limit,
			since:    core.TaskSince(v.ID, events, f.planBlob),
			handoffs: parsed(f.files["handoff"], core.ParseHandoff),
		}
		in.blocked = core.BlockedTasks(v.Status, in.handoffs, parsed(f.files["messages"], core.ParseMessage))
		for _, t := range core.TaskViews(v.Status, v.Plan) {
			c, ok, err := in.crewmate(t)
			if err != nil {
				return nil, nil, err
			}
			if ok {
				crew = append(crew, c)
			}
		}
	}
	return crew, finished, nil
}

// crewPlan is what the Crewmates of one plan are read from.
type crewPlan struct {
	index.Plan
	now      time.Time
	dir      runDir
	runner   core.RunnerView
	waiting  map[string]crewWait
	events   []core.Event
	since    map[string]time.Time
	handoffs []core.Handoff
	blocked  map[string][]core.Message
	limit    float64
}

// crewmate returns the Crewmate of the Task t; ok is false when it has none:
// no session of this clone, or a Claim that is not its runner's.
func (p crewPlan) crewmate(t core.TaskView) (c crewmateJSON, ok bool, err error) {
	c = crewmateJSON{
		ID: p.ShortID + "/" + t.ID, Plan: p.ID.String(), ShortID: p.ShortID, Title: p.Title,
		Task: t.ID, Text: t.Text,
	}
	log := p.dir.taskLog(p.ShortID, t.ID)
	info, err := os.Stat(log)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return c, false, err
	}
	hasLog := err == nil
	rec, hasRecord := p.dir.readRecord(p.ShortID, t.ID)
	wait, queued := p.dir.queuedTask(p.waiting, p.Plan, t.ID)
	if queued {
		c.Wait = &wait
	}
	if !hasLog && !hasRecord && !queued {
		return c, false, nil
	}
	switch t.State {
	case core.TaskClaimed:
		st, stopped := p.dir.stopped(p.Plan, t.ID)
		_, stuck := p.dir.stuck(p.Plan, t.ID)
		switch {
		case !p.runner.Claims[t.ID]:
			return c, false, nil
		case stopped:
			c.State, c.StoppedBy = crewStopped, &st.By
		case stuck:
			c.State = crewStuck
		case queued:
			c.State = crewQueued
		case p.runner.Works():
			c.State = crewWorking
		default:
			c.State = crewInterrupted
		}
	case core.TaskPaused:
		c.State = crewPaused
		if len(p.blocked[t.ID]) > 0 {
			c.State = crewBlocked
		}
		if queued {
			c.State = crewQueued
		}
	case core.TaskCompleted:
		c.State = crewCompleted
	default:
		if !queued {
			return c, false, nil // the runner is about to claim it
		}
		c.State = crewQueued
	}
	if c.State != crewQueued {
		c.Wait = nil
	}
	cost, _ := p.dir.readCost(p.ShortID, t.ID)
	c.Cost = crewBudget{crewCost: cost, Max: p.limit}.json()
	status := p.Status.Tasks[t.ID]
	model := rec.Model
	for _, h := range p.handoffs {
		if h.ID.String() != status.Handoff {
			continue
		}
		report := firstLine(h.Note)
		c.LastReport = &report
		if t.State != core.TaskClaimed {
			model = h.Model
		}
	}
	if rep, ok := p.dir.newestReport(p.ShortID, t.ID); ok {
		c.Report = &crewReportJSON{ID: rep.ID, Kind: rep.Kind}
		if c.State == crewStuck || c.atLimit() || c.StoppedBy != nil && *c.StoppedBy == bySpend {
			line := firstLine(rep.Text)
			c.LastReport = &line
		}
	}
	if model != "" {
		c.Model = &model
	}
	for _, e := range p.events {
		if e.ID == status.Claim.Event {
			c.Start = crewTime(e.At)
		}
	}
	if at, known := p.since[t.ID]; known && t.State != core.TaskClaimed {
		c.End = crewTime(at)
	}
	if hasLog {
		c.LastActivity = crewTime(info.ModTime())
	}
	if hasLog && c.State == crewWorking {
		entry, written, err := lastEntry(log)
		if err != nil {
			return c, false, err
		}
		c.LastEntry = entry
		// The runner keeps the log open, and Windows may bring the change time
		// of an open file up to date only when it is closed.
		last := latest(info.ModTime(), written)
		c.LastActivity = crewTime(last)
		// The log of an earlier session is older than this Claim or this run.
		if c.Start != nil {
			last = latest(last, *c.Start)
		}
		c.Quiet = p.now.Sub(latest(last, p.runner.At)) >= quietAfter
	}
	return c, true, nil
}

func latest(a, b time.Time) time.Time {
	if b.After(a) {
		return b
	}
	return a
}

func crewTime(t time.Time) *time.Time {
	t = t.UTC().Truncate(time.Second)
	return &t
}

// lastEntry returns the last text or tool call in the tail of a log, nil when
// there is none, and when the last line of any kind was written, the zero time
// when no line says it. bfc crew status runs every few seconds, so it is cut to what
// one line can show.
func lastEntry(log string) (entry *crewEntryJSON, written time.Time, err error) {
	entries, _, err := readRunLog(log, -1)
	if err != nil {
		return nil, written, err
	}
	for _, e := range entries {
		if e.At != nil {
			written = latest(written, *e.At)
		}
	}
	for _, e := range slices.Backward(entries) {
		if e.Kind != agent.Text && e.Kind != agent.ToolUse {
			continue
		}
		out := e.json()
		out.Text, out.Input = clip(out.Text, entryShown), clipInput(out.Input)
		return &out, written, nil
	}
	return nil, written, nil
}

// entryShown is how many characters of a text the last entry keeps.
const entryShown = 300

// clipInput cuts the texts of a tool's input and leaves out its lists and
// objects.
func clipInput(input json.RawMessage) json.RawMessage {
	var fields map[string]any
	if json.Unmarshal(input, &fields) != nil {
		return nil
	}
	for name, v := range fields {
		switch v := v.(type) {
		case string:
			fields[name] = clip(v, entryShown)
		case []any, map[string]any:
			delete(fields, name)
		}
	}
	out, err := json.Marshal(fields)
	if err != nil {
		return nil
	}
	return out
}

// runTailBytes is where the reading of a long log starts, from its end, so
// that a long-lived session cannot fill the memory of the reader.
const runTailBytes = 256 * 1024

// readRunLog reads the log of a Task from the byte offset after on, and
// returns next, the offset for the next call. With after negative or beyond
// the end of the file it starts at the first whole line of the last
// runTailBytes. A last line that is still being written is left for the next
// call, and a line that is no logLine is skipped.
func readRunLog(path string, after int64) (entries []logLine, next int64, err error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = f.Close() }()
	info, err := f.Stat()
	if err != nil {
		return nil, 0, err
	}
	tail := false
	if after < 0 || after > info.Size() {
		// One byte more tells whether the tail starts at a line.
		after = max(info.Size()-runTailBytes-1, 0)
		tail = after > 0
	}
	if _, err := f.Seek(after, io.SeekStart); err != nil {
		return nil, 0, err
	}
	data, err := io.ReadAll(f)
	if err != nil {
		return nil, 0, err
	}
	data = data[:bytes.LastIndexByte(data, '\n')+1]
	next = after + int64(len(data))
	if tail {
		_, data, _ = bytes.Cut(data, []byte("\n"))
	}
	for row := range bytes.Lines(data) {
		var e logLine
		if json.Unmarshal(row, &e) == nil && e.Kind != "" {
			entries = append(entries, e)
		}
	}
	return entries, next, nil
}

func (e logLine) json() crewEntryJSON {
	return crewEntryJSON{At: e.At, Kind: e.Kind, Text: e.Text, Tool: e.Tool, ToolID: e.ToolID, Input: e.Input, ID: e.ID, From: e.From}
}

// lines is the entry as text for a terminal, without control characters and
// blank lines.
func (e logLine) lines() []string {
	text := e.Text
	if text == "" && e.Tool != "" {
		text = e.Tool + " " + string(e.Input)
	}
	if e.Kind == agent.Read {
		text = said(e.From) + text
	}
	var lines []string
	for line := range strings.SplitSeq(text, "\n") {
		line = strings.Map(func(r rune) rune {
			switch {
			case r == '\t':
				return ' '
			case r < 32 || r == 127:
				return -1
			}
			return r
		}, ansi.Strip(line))
		if strings.TrimSpace(line) != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

func printCrew(w io.Writer, crew []crewmateJSON) error {
	if len(crew) == 0 {
		_, err := fmt.Fprintln(w, "No crewmates: the runner of this clone started no session for a Task of an open plan, and no question is open.")
		return err
	}
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	for _, c := range crew {
		note := "-"
		if c.LastActivity != nil {
			note = "last activity " + formatTime(*c.LastActivity)
		}
		if c.StoppedBy != nil {
			note = "by " + senderName(*c.StoppedBy)
		}
		if c.atLimit() {
			note += "; " + allowCommand(c.ID) + " allows more"
		}
		if c.Wait != nil {
			note = c.Wait.text() + " since " + formatTime(c.Wait.Since)
		}
		if c.State == crewStuck {
			note = "waits for the First mate; " + steerCommand(c.ShortID, c.Task) + " says something to it"
		}
		if c.Quiet {
			note = "quiet since " + formatTime(*c.LastActivity)
		}
		if cost := c.Cost.text(); cost != "" {
			note += ", cost " + cost
		}
		_, _ = fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", c.ID, c.State, note, firstLine(c.Text))
		if c.LastReport != nil {
			_, _ = fmt.Fprintf(tw, "\t\t\t%s\n", *c.LastReport)
		}
	}
	return tw.Flush()
}

// said is how the log starts what someone said to the Crewmate.
func said(from string) string { return "[" + senderName(from) + "] " }

func printCrewLog(w io.Writer, entries []logLine, unread []crewWords) error {
	for _, m := range unread {
		entries = append(entries, logLine{At: &m.At, Kind: agent.Text, Text: "(not read yet) " + said(m.From) + m.Text})
	}
	for _, e := range entries {
		at := strings.Repeat(" ", len("15:04:05"))
		if e.At != nil {
			at = e.At.Local().Format("15:04:05")
		}
		for _, line := range e.lines() {
			if _, err := fmt.Fprintf(w, "%s  %s\n", at, line); err != nil {
				return err
			}
		}
	}
	return nil
}
