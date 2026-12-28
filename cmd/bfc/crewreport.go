package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/oklog/ulid/v2"
	"github.com/spf13/cobra"

	"github.com/admSla99/BeforeCode/internal/agent/claude"
	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/index"
	"github.com/admSla99/BeforeCode/internal/store"
)

// This file is bfc crew report and what the runner does with a Crewmate that
// is stuck (issue #325, ADR 0058), with these files beside those of
// crewwords.go:
//
//	T-<n>.reports/<ULID>.json  the reports of the Crewmate; none is changed
//	T-<n>.stuck.json           the report of a Crewmate that is stuck and waits
//	                           for the First mate: nothing takes its Task up
//	T-<n>.helped               the Claim under which the First mate used its
//	                           one attempt
//	finished.json              when the runner finished the plan

// The kinds of a report.
const (
	reportDone     = "done"
	reportStuck    = "stuck"
	reportDecision = "decision"
	// reportAnswer is that of a Crewmate for a question (ADR 0060).
	reportAnswer = "answer"
	// reportLimit is only written by bfc: the Crewmate used up its cost limit.
	reportLimit = "limit"
	// reportSpend is only written by bfc too: the account may spend no more.
	reportSpend = "spend"
)

// byBfc marks a report that bfc wrote because the Crewmate did not.
const byBfc = "bfc"

// crewReport is what a Crewmate says at the end of its turn.
type crewReport struct {
	ID   string `json:"id"`
	Kind string `json:"kind"`
	// By is byBfc for a report that bfc wrote, "" for the Crewmate's own.
	By          string   `json:"by,omitempty"`
	Text        string   `json:"text"`
	Options     []string `json:"options,omitempty"`
	Recommended string   `json:"recommended,omitempty"`
	// NoChecks is why done has no reading of its checks.
	NoChecks string `json:"no_checks,omitempty"`
	// Sure is how sure an answer is: high, medium or low.
	Sure  string    `json:"sure,omitempty"`
	Claim string    `json:"claim"`
	At    time.Time `json:"at"`
}

func newCrewReportCmd() *cobra.Command {
	var rep crewReport
	cmd := &cobra.Command{
		Use:   "report <done|stuck|decision|answer> [-m <text>]",
		Short: "For a crewmate: say at the end of its turn that it is done, is stuck, needs a decision or has the answer",
		Long: `For a crewmate, as the last command of its turn:

  done      the Task is finished and committed: bfc merges it
  stuck     it cannot go on; the text says what fails and what was tried
  decision  only a person can decide; the text is the Question, with likely
            answers in --option and the best one in --recommend, as in bfc ask

A crewmate for a question reports stuck or

  answer    with --sure high, medium or low: the answer first, then the
            headings ## Evidence and ## Not checked, each on its own line

After a merge conflict, done counts only with a reading that bfc evidence run
made since, or with --no-checks and the reason.

The text comes from -m or, without it, from stdin. The last report of a turn
counts. It finds the Task or the question from its own session and refuses to run anywhere
else.`,
		Args:      cobra.ExactArgs(1),
		ValidArgs: []string{reportDone, reportStuck, reportDecision, reportAnswer},
		RunE: func(cmd *cobra.Command, args []string) error {
			rep.Kind = args[0]
			if cmd.Flags().Changed("no-checks") && (rep.Kind != reportDone || strings.TrimSpace(rep.NoChecks) == "") {
				return fmt.Errorf("bfc crew report: --no-checks goes with %s and needs a reason", reportDone)
			}
			if err := writeReport(cmd, rep); err != nil {
				return fmt.Errorf("bfc crew report: %w", err)
			}
			_, err := fmt.Fprintf(cmd.OutOrStdout(), "reported %s; end your turn now.\n", rep.Kind)
			return err
		},
	}
	cmd.Flags().StringVarP(&rep.Text, "message", "m", "", "the text of the report (default: read from stdin)")
	cmd.Flags().StringArrayVar(&rep.Options, "option", nil, "with decision: a likely answer (repeat for 2 to 5 options)")
	cmd.Flags().StringVar(&rep.Recommended, "recommend", "", "with decision: the option you recommend")
	cmd.Flags().StringVar(&rep.Sure, "sure", "", "with answer: how sure it is, high, medium or low")
	cmd.Flags().StringVar(&rep.NoChecks, "no-checks", "", "with done: the reason there is no reading of bfc evidence run")
	return cmd
}

// crewSession returns the Task of the Crewmate whose session runs the command;
// ok is false in every other session and in a terminal.
func crewSession(cmd *cobra.Command) (short, task string, ok bool) {
	mark, _ := lookupEnv(cmd, runEnv)
	if questionMark(mark) {
		return questionDir, strings.TrimPrefix(mark, questionDir+"/"), true
	}
	m := taskCrewID.FindStringSubmatch(mark)
	if m == nil {
		return "", "", false
	}
	return m[1], m[2], true
}

// The headings that an answer has after the answer itself.
var answerHeadings = []string{"## Evidence", "## Not checked"}

// checkAnswer says what the report of a Crewmate for a question lacks.
func checkAnswer(rep crewReport) error {
	if rep.Kind != reportAnswer && rep.Kind != reportStuck {
		return fmt.Errorf("%q is no report of a crewmate for a question; it is %s or %s", rep.Kind, reportAnswer, reportStuck)
	}
	if rep.Kind == reportStuck {
		if rep.Sure != "" {
			return fmt.Errorf("--sure goes with %s", reportAnswer)
		}
		return nil
	}
	var missing []string
	if !slices.Contains([]string{"high", "medium", "low"}, rep.Sure) {
		missing = append(missing, "--sure with high, medium or low")
	}
	lines := strings.Split(strings.ReplaceAll(rep.Text, "\r", ""), "\n")
	for _, h := range answerHeadings {
		if !slices.ContainsFunc(lines, func(l string) bool { return strings.EqualFold(strings.TrimSpace(l), h) }) {
			missing = append(missing, "the heading "+h)
		}
	}
	if strings.HasPrefix(strings.TrimSpace(rep.Text), "#") {
		missing = append(missing, "the answer itself, before the first heading")
	}
	if len(missing) > 0 {
		return fmt.Errorf("the answer lacks %s; nothing was reported", strings.Join(missing, ", "))
	}
	return nil
}

// writeReport checks the report of the Crewmate that runs the command and
// writes it.
func writeReport(cmd *cobra.Command, rep crewReport) error {
	short, task, ok := crewSession(cmd)
	if !ok {
		return errors.New("only a crewmate reports, in the session that bfc started for it")
	}
	if short == questionDir {
		return writeAnswer(cmd, task, rep)
	}
	if rep.Kind == reportAnswer || rep.Sure != "" {
		return fmt.Errorf("%s and --sure are for a question; the report of a Task is %s, %s or %s", reportAnswer, reportDone, reportStuck, reportDecision)
	}
	if !slices.Contains([]string{reportDone, reportStuck, reportDecision}, rep.Kind) {
		return fmt.Errorf("%q is no report; it is %s, %s or %s", rep.Kind, reportDone, reportStuck, reportDecision)
	}
	if rep.Kind != reportDecision && (len(rep.Options) > 0 || rep.Recommended != "") {
		return fmt.Errorf("--option and --recommend go with %s", reportDecision)
	}
	var err error
	if rep.Text, err = messageText(cmd, rep.Text); err != nil {
		return err
	}
	for i := range rep.Options {
		rep.Options[i] = strings.TrimSpace(rep.Options[i])
	}
	rep.Text, rep.Recommended = strings.TrimSpace(rep.Text), strings.TrimSpace(rep.Recommended)
	rep.NoChecks = strings.TrimSpace(rep.NoChecks)
	ctx := cmd.Context()
	s, err := openPlans(cmd, forReading)
	if err != nil {
		return err
	}
	v, err := resolvePlan(ctx, s, short)
	if err != nil {
		return err
	}
	if err := core.CheckOptions(rep.question(v)); err != nil {
		return err
	}
	d, err := runDirOf(ctx, s)
	if err != nil {
		return err
	}
	ts := v.Status.Tasks[task]
	if _, ours := d.ours(v, task); !ours || ts.State != core.TaskClaimed {
		return fmt.Errorf("the runner of this clone does not hold %s of %s any more, so nothing reads a report; end your turn", task, short)
	}
	rep.Claim = ts.Claim.Event.String()
	_, err = d.addReport(short, task, rep)
	return err
}

// writeAnswer is writeReport for the Crewmate id, which has a question.
func writeAnswer(cmd *cobra.Command, id string, rep crewReport) error {
	if len(rep.Options) > 0 || rep.Recommended != "" || rep.NoChecks != "" {
		return errors.New("--option, --recommend and --no-checks are for a Task")
	}
	var err error
	if rep.Text, err = messageText(cmd, rep.Text); err != nil {
		return err
	}
	rep.Text, rep.Claim = strings.TrimSpace(rep.Text), id
	if err := checkAnswer(rep); err != nil {
		return err
	}
	s, err := openPlans(cmd, forReading)
	if err != nil {
		return err
	}
	d, err := runDirOf(cmd.Context(), s)
	if err != nil {
		return err
	}
	if rec, ok := d.readQuestion(id); !ok || rec.Question.Closed != nil {
		return fmt.Errorf("%s is closed, so nothing reads a report; end your turn", id)
	}
	_, err = d.addReport(questionDir, id, rep)
	return err
}

// question is the Question to the plan author that a report decision asks.
func (r crewReport) question(v index.Plan) core.Message {
	return core.Message{To: []string{v.Status.Author.Email}, Body: r.Text, Options: r.Options, Recommended: r.Recommended}
}

func (d runDir) reportsDir(short, task string) string { return d.taskFile(short, task, ".reports") }
func (d runDir) stuckMark(short, task string) string  { return d.taskFile(short, task, ".stuck.json") }
func (d runDir) helped(short, task string) string     { return d.taskFile(short, task, ".helped") }

// addReport writes a report as a new file, with its ID and time.
func (d runDir) addReport(short, task string, rep crewReport) (crewReport, error) {
	rep.ID, rep.At = ulid.Make().String(), time.Now().UTC()
	if err := os.MkdirAll(d.reportsDir(short, task), 0o755); err != nil {
		return rep, err
	}
	return rep, writeJSON(filepath.Join(d.reportsDir(short, task), rep.ID+".json"), rep)
}

func readReport(path string) (crewReport, bool) {
	data, err := os.ReadFile(path)
	var rep crewReport
	return rep, err == nil && json.Unmarshal(data, &rep) == nil && rep.ID != ""
}

// reports returns the reports of the Crewmate that came after the report with
// the ID after, "" for all of them, oldest first.
func (d runDir) reports(short, task, after string) []crewReport {
	entries, _ := os.ReadDir(d.reportsDir(short, task)) // by name, which is by time
	var out []crewReport
	for _, e := range entries {
		id, ok := strings.CutSuffix(e.Name(), ".json")
		if _, err := ulid.ParseStrict(id); !ok || err != nil || id <= after {
			continue
		}
		if rep, ok := readReport(filepath.Join(d.reportsDir(short, task), e.Name())); ok {
			out = append(out, rep)
		}
	}
	return out
}

// newestReport returns the last report of the Crewmate, false without one.
func (d runDir) newestReport(short, task string) (crewReport, bool) {
	all := d.reports(short, task, "")
	if len(all) == 0 {
		return crewReport{}, false
	}
	return all[len(all)-1], true
}

// stuck returns the report of a Crewmate that is stuck and waits for the First
// mate, false when it does not.
func (d runDir) stuck(v index.Plan, task string) (crewReport, bool) {
	ts := v.Status.Tasks[task]
	if ts.State != core.TaskClaimed {
		return crewReport{}, false
	}
	rep, ok := readReport(d.stuckMark(v.ShortID, task))
	return rep, ok && rep.Claim == ts.Claim.Event.String()
}

// waitsForWords reports whether the Crewmate of the Task is stopped or stuck:
// no turn of it runs, and only words start one.
func (d runDir) waitsForWords(v index.Plan, task string) bool {
	_, stopped := d.stopped(v, task)
	_, stuck := d.stuck(v, task)
	return stopped || stuck
}

// waitingLines says of each Crewmate of v that is stopped or stuck what starts
// it again.
func (d runDir) waitingLines(v index.Plan) []string {
	var out []string
	for _, t := range core.TaskViews(v.Status, v.Plan) {
		if d.waitsForWords(v, t.ID) {
			out = append(out, staysWaiting(d, v, t.ID))
		}
	}
	return out
}

// staysWaiting is the line of one Crewmate that is stopped or stuck.
func staysWaiting(d runDir, v index.Plan, task string) string {
	if rep, ok := d.stuck(v, task); ok {
		return fmt.Sprintf("%s/%s is stuck and waits for the First mate: %s (%s says something to it.)", v.ShortID, task, firstLine(rep.Text), steerCommand(v.ShortID, task))
	}
	return staysStopped(d, v, task)
}

// hasFirstmate reports whether the First mate of this clone ever ran, so that
// it can be woken: it keeps a snapshot then.
func (d runDir) hasFirstmate() bool {
	return isFile(filepath.Join(filepath.Dir(string(d)), "firstmate", "snapshot.json"))
}

// helpUsed reports whether the First mate used its one attempt under the Claim.
func (d runDir) helpUsed(short, task, claim string) bool {
	data, err := os.ReadFile(d.helped(short, task))
	return err == nil && string(data) == claim
}

// planFinished is what finished.json has.
type planFinished struct {
	At time.Time `json:"at"`
}

func (d runDir) finishedFile(short string) string {
	return filepath.Join(d.plan(short), "finished.json")
}

// finished returns when the runner finished the plan first, false when it did
// not.
func (d runDir) finished(short string) (time.Time, bool) {
	data, err := os.ReadFile(d.finishedFile(short))
	var f planFinished
	return f.At, err == nil && json.Unmarshal(data, &f) == nil
}

// setFinished keeps when the runner finished the plan, once: a later run of a
// finished plan is no news.
func (d runDir) setFinished(short string) error {
	if _, ok := d.finished(short); ok {
		return nil
	}
	return writeJSON(d.finishedFile(short), planFinished{At: time.Now().UTC()})
}

// blockTask gives the Task of a stuck Crewmate back with its report, so that it
// is Blocked and in the Inbox (ADR 0047). For a decision the same commit has
// the Question to the plan author, so that it is asked once. The caller holds
// the lock of the Task; sharing is left to it, because that may take long.
func blockTask(ctx context.Context, cmd *cobra.Command, s *store.Store, d runDir, v index.Plan, task string, rep crewReport) error {
	note, flags := rep.Text, handoffFlags{}
	if rep.Kind == reportDecision {
		q := rep.question(v)
		flags.question = &q
		note = "It needs a decision of the plan author: " + firstLine(rep.Text)
	}
	if _, _, err := handoffTask(ctx, cmd, s, v, task, note, false, claude.Name, flags); err != nil {
		return err
	}
	d.dropRecord(v.ShortID, task)
	return nil
}
