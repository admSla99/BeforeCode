package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/oklog/ulid/v2"
	"github.com/spf13/cobra"

	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/index"
	"github.com/admSla99/BeforeCode/internal/store"
)

func newEvidenceCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "evidence",
		Short: "Record readings of the checks of a Task you hold",
		Long: `Evidence is what a completing Handoff records about its Task (ADR 0039).
bfc evidence run makes the readings; bfc handoff --done copies them.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
	}
	cmd.AddCommand(newEvidenceRunCmd())
	return cmd
}

func newEvidenceRunCmd() *cobra.Command {
	var rejects bool
	var task string
	cmd := &cobra.Command{
		Use:   "run [--rejects] [--task T-n] -- <command> [args...]",
		Short: "Run a check and record its reading for the Task you hold",
		Long: `Run the command in the working directory and record a reading of it for
the Task of the Current plan that you hold (ADR 0039): the command, its
result and the end of what it printed (at most 40 lines and 4 KB). The
result is passed when the command exits with status 0 and failed otherwise.
With --rejects, which records a new test run against code it should reject,
it is passed when the command fails.

The reading stays in this clone, under .git/beforecode/evidence/<Short ID>/T-n/;
bfc handoff --done copies the readings made since the Claim into the Handoff.
With more than one Task held, --task names the Task. bfc exits with the status
of the command, so a failed check still fails the shell.`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runEvidenceRun(cmd, task, rejects, args)
		},
	}
	cmd.Flags().BoolVar(&rejects, "rejects", false, "the run is against code the test should reject: it passes when the command fails")
	cmd.Flags().StringVar(&task, "task", "", "the Task the reading is for, when you hold more than one")
	return cmd
}

// commandLine is the command as it is recorded: arguments with a space or a
// shell character are quoted, so that `-run 'A|B'` does not read as a pipe.
func commandLine(args []string) string {
	parts := make([]string, len(args))
	for i, a := range args {
		parts[i] = a
		if a == "" || strings.ContainsAny(a, " \t\n\"'\\|&;<>()$`*?[]{}!#~") {
			parts[i] = "'" + strings.ReplaceAll(a, "'", `'\''`) + "'"
		}
	}
	return strings.Join(parts, " ")
}

func runEvidenceRun(cmd *cobra.Command, task string, rejects bool, args []string) error {
	ctx := cmd.Context()
	s, err := openPlans(cmd, forReading)
	if err != nil {
		return err
	}
	v, err := currentPlan(ctx, s)
	if err != nil {
		return err
	}
	actor, err := currentUser(ctx, s)
	if err != nil {
		return err
	}
	task, err = heldTask(v, actor, task)
	if err != nil {
		return err
	}
	dir, err := evidenceDir(ctx, s, v.ShortID, task)
	if err != nil {
		return err
	}
	wd, err := workDir(cmd)
	if err != nil {
		return err
	}
	c := exec.CommandContext(ctx, args[0], args[1:]...)
	c.Dir = wd
	c.Env = append(os.Environ(), extraEnv(cmd)...)
	c.Stdin = cmd.InOrStdin()
	tail := &tailBuffer{max: 64 * 1024}
	c.Stdout = io.MultiWriter(cmd.OutOrStdout(), tail)
	c.Stderr = io.MultiWriter(cmd.ErrOrStderr(), tail)
	runErr := c.Run()
	exit := 0
	if runErr != nil {
		var exitErr *exec.ExitError
		if !errors.As(runErr, &exitErr) {
			// The command did not start: nothing ran, so there is no reading.
			return fmt.Errorf("cannot run %s: %w", args[0], runErr)
		}
		exit = exitErr.ExitCode()
	}
	result := core.CheckPassed
	if (exit == 0) == rejects {
		result = core.CheckFailed
	}
	r := core.EvidenceCheck{
		Command: commandLine(args), Result: result, Rejects: rejects, Output: core.TrimOutput(tail.String()),
	}
	// The reading's ID is later than the Claim even when this clock runs
	// behind the Event IDs (ADR 0023), so the Handoff counts it.
	claim := v.Status.Tasks[task].Claim.Event
	id := core.NewEventIDs(time.Now(), claim, rand.Reader).Next()
	if err := writeReading(dir, id, r); err != nil {
		return err
	}
	what := result
	if rejects {
		what += " (rejects)"
	}
	_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "evidence: %s for %s of %s: %s\n", what, task, v.ShortID, r.Command)
	if exit != 0 {
		return &exitCodeError{code: exit, err: fmt.Errorf("the command exited with status %d", exit)}
	}
	return nil
}

// heldTask returns the Task of v that actor holds: want when given, else the
// only one.
func heldTask(v index.Plan, actor core.Person, want string) (string, error) {
	if want != "" {
		want = strings.ToUpper(want)
		if err := core.CheckHandoff(v.Status, v.Plan, want, actor); err != nil {
			return "", err
		}
		return want, nil
	}
	var held []string
	for id, ts := range v.Status.Tasks {
		if ts.State == core.TaskClaimed && strings.EqualFold(ts.Claim.Holder.Email, actor.Email) {
			held = append(held, id)
		}
	}
	slices.Sort(held)
	switch len(held) {
	case 0:
		return "", fmt.Errorf("you hold no Task of %s; bfc claim takes one", v.ShortID)
	case 1:
		return held[0], nil
	}
	return "", fmt.Errorf("you hold %s of %s; name the Task with --task T-n", strings.Join(held, ", "), v.ShortID)
}

// evidenceDir is where this clone keeps the Evidence of a Task, shared by
// the worktrees of the clone; the plans ref never carries it.
func evidenceDir(ctx context.Context, s *store.Store, shortID, task string) (string, error) {
	common, err := s.CommonDir(ctx)
	if err != nil {
		return "", err
	}
	return filepath.Join(common, "beforecode", "evidence", shortID, task), nil
}

// readingsDir holds the readings inside the Evidence folder of a Task; the
// files next to it are the Task's files.
const readingsDir = "readings"

func writeReading(dir string, id ulid.ULID, r core.EvidenceCheck) error {
	data, err := json.Marshal(r)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(dir, readingsDir), 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, readingsDir, id.String()+".json"), data, 0o644)
}

// readingsSince returns the readings of the Task made after its Claim, oldest
// first, as the checks of a Handoff.
func readingsSince(dir string, claim ulid.ULID) ([]core.EvidenceCheck, error) {
	entries, err := os.ReadDir(filepath.Join(dir, readingsDir))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var checks []core.EvidenceCheck
	for _, e := range entries { // ReadDir sorts by name, which is ULID order
		id, err := ulid.ParseStrict(strings.TrimSuffix(e.Name(), ".json"))
		if err != nil || id.Compare(claim) <= 0 {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, readingsDir, e.Name()))
		if err != nil {
			return nil, err
		}
		var r core.EvidenceCheck
		if err := json.Unmarshal(data, &r); err != nil {
			return nil, fmt.Errorf("reading %s: %w", e.Name(), err)
		}
		checks = append(checks, r)
	}
	return checks, nil
}

// evidenceFiles lists the files kept for the Task with their SHA-256, never
// their content.
func evidenceFiles(dir string) ([]core.EvidenceFile, error) {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var files []core.EvidenceFile
	for _, e := range entries {
		if !e.Type().IsRegular() {
			continue
		}
		f, err := os.Open(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}
		h := sha256.New()
		_, err = io.Copy(h, f)
		_ = f.Close()
		if err != nil {
			return nil, err
		}
		files = append(files, core.EvidenceFile{Name: e.Name(), SHA256: hex.EncodeToString(h.Sum(nil))})
	}
	return files, nil
}

// tailBuffer keeps the last max bytes written to it, and up to twice that.
type tailBuffer struct {
	max int
	buf bytes.Buffer
}

func (t *tailBuffer) Write(p []byte) (int, error) {
	t.buf.Write(p)
	if t.buf.Len() > 2*t.max {
		rest := slices.Clone(t.buf.Bytes()[t.buf.Len()-t.max:])
		t.buf.Reset()
		t.buf.Write(rest)
	}
	return len(p), nil
}

func (t *tailBuffer) String() string { return t.buf.String() }
