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

	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/index"
	"github.com/admSla99/BeforeCode/internal/store"
	"github.com/admSla99/BeforeCode/internal/tui"
	"github.com/spf13/cobra"
)

const sessionModelEnv = "BFC_MODEL"

type retryModel struct {
	Model string `json:"model"`
	Steps int    `json:"steps"`
}

func (d runDir) retryPath(short, task string, pending bool) string {
	suffix := ".model.json"
	if pending {
		suffix = ".retry.json"
	}
	return filepath.Join(d.plan(short), task+suffix)
}
func (d runDir) readModel(short, task string, pending bool) (retryModel, error) {
	data, err := os.ReadFile(d.retryPath(short, task, pending))
	if errors.Is(err, os.ErrNotExist) {
		return retryModel{}, nil
	}
	if err != nil {
		return retryModel{}, err
	}
	var m retryModel
	err = json.Unmarshal(data, &m)
	return m, err
}
func (d runDir) retryPending(short, task string) bool {
	_, err := os.Stat(d.retryPath(short, task, true))
	return err == nil
}

func retryOptions(ctx context.Context, cmd *cobra.Command, s *store.Store, v index.Plan) (map[string]string, error) {
	out := map[string]string{}
	if checkPerson(cmd) != nil || !core.HasWork(v.Status.State) {
		return out, nil
	}
	cfg, _, err := readConfig(s)
	if err != nil {
		return nil, err
	}
	d, err := runDirOf(ctx, s)
	if err != nil {
		return nil, err
	}
	hs, err := pausedHandoffs(ctx, s, v)
	if err != nil {
		return nil, err
	}
	msgs, err := readMessages(ctx, s, v.ID)
	if err != nil {
		return nil, err
	}
	me, err := currentUser(ctx, s)
	if err != nil {
		return nil, err
	}
	pl := core.PlanWork{Status: v.Status, Plan: v.Plan, Handoffs: hs, Messages: msgs}
	for _, b := range core.BlockedItems(me, core.PlanRef{}, pl, core.BlockedTasks(v.Status, hs, msgs)) {
		if d.retryPending(v.ShortID, b.Task) {
			continue
		}
		m, err := d.readModel(v.ShortID, b.Task, false)
		if err != nil {
			return nil, err
		}
		if m.Steps >= 2 {
			continue
		}
		current := cfg.Model()
		for _, h := range hs {
			if h.ID.String() == v.Status.Tasks[b.Task].Handoff && h.Model != "" {
				current = h.Model
			}
		}
		if m.Model != "" {
			current = m.Model
		}
		i := slices.Index(cfg.Models, current)
		if i >= 0 && i < 2 && i+1 < len(cfg.Models) {
			out[b.Task] = cfg.Models[i+1]
		}
	}
	return out, nil
}

// A pending request is exclusive: two presses cannot spend two ladder steps.
// The runner consumes it only after claiming the Task, preserving it on a failed Claim.
func requestTaskRetry(cmd *cobra.Command, short, task string) (string, error) {
	if err := checkPerson(cmd); err != nil {
		return "", err
	}
	ctx := cmd.Context()
	s, err := openPlans(cmd, forWriting)
	if err != nil {
		return "", err
	}
	v, err := resolvePlan(ctx, s, short)
	if err != nil {
		return "", err
	}
	options, err := retryOptions(ctx, cmd, s, v)
	if err != nil {
		return "", err
	}
	model := options[task]
	if model == "" {
		return "", errors.New("no stronger-model retry is available for this Task")
	}
	d, err := runDirOf(ctx, s)
	if err != nil {
		return "", err
	}
	m, err := d.readModel(v.ShortID, task, false)
	if err != nil {
		return "", err
	}
	m.Model, m.Steps = model, m.Steps+1
	data, err := json.Marshal(m)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(d.plan(v.ShortID), 0o755); err != nil {
		return "", err
	}
	f, err := os.CreateTemp(d.plan(v.ShortID), ".retry-*")
	if err != nil {
		return "", err
	}
	defer func() { _ = os.Remove(f.Name()) }()
	_, writeErr := f.Write(data)
	if err := errors.Join(writeErr, f.Close()); err != nil {
		return "", err
	}
	// Link publishes the complete request without replacing another press.
	if err := os.Link(f.Name(), d.retryPath(v.ShortID, task, true)); err != nil {
		return "", err
	}
	return model, nil
}

func newRunRetryCmd() *cobra.Command {
	return &cobra.Command{Use: "retry <id> <T-n>", Short: "Retry a Blocked Task on the next model (for a person)", Args: cobra.ExactArgs(2), RunE: func(cmd *cobra.Command, args []string) error {
		model, err := requestTaskRetry(cmd, args[0], args[1])
		if err != nil {
			return err
		}
		_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Retrying %s on model %s.\n", args[1], model)
		return runRun(cmd, args[0], true)
	}}
}
func (p *tuiPlans) RetryTask(ctx context.Context, short, task string) error {
	cmd := *p.cmd
	cmd.SetContext(withPlace(ctx, placeOf(p.cmd)))
	if _, err := requestTaskRetry(&cmd, short, task); err != nil {
		return err
	}
	return runRun(&cmd, short, true)
}

var _ tui.TaskRetrier = (*tuiPlans)(nil)

func (d runDir) hasRetry(short string) bool {
	entries, _ := os.ReadDir(d.plan(short))
	return slices.ContainsFunc(entries, func(e os.DirEntry) bool { return strings.HasSuffix(e.Name(), ".retry.json") })
}
