// Package service is the Wails service of the Desktop app: the methods the
// frontend calls. It reaches plans only by running bfc through bfccli
// (ADR 0027).
package service

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"

	"github.com/admSla99/BeforeCode/desktop/internal/bfccli"
)

// InstallURL is where the README says how to install bfc.
const InstallURL = "https://github.com/admSla99/BeforeCode#getting-started"

// Person is an author or a viewer as bfc prints them.
type Person struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

// Plan is one plan of bfc list --json, with the fields the list shows.
type Plan struct {
	ShortID      string   `json:"short_id"`
	Title        string   `json:"title"`
	State        string   `json:"state"`
	Author       Person   `json:"author"`
	Labels       []string `json:"labels"`
	LastActivity string   `json:"last_activity"`
}

// Ref is a part of the plan a Message may point at (bfc show --json refs).
type Ref struct {
	Label string `json:"label"`
	Ref   string `json:"ref"`
}

// PlanDetail is one plan as bfc show --json prints it, with the fields the
// plan view uses.
type PlanDetail struct {
	ID                 string    `json:"id"`
	ShortID            string    `json:"short_id"`
	Title              string    `json:"title"`
	State              string    `json:"state"`
	Author             Person    `json:"author"`
	Labels             []string  `json:"labels"`
	Created            *string   `json:"created"`
	LastActivity       string    `json:"last_activity"`
	Approvals          int       `json:"approvals"`
	RequiredApprovals  int       `json:"required_approvals"`
	Intent             string    `json:"intent"`
	Plan               *string   `json:"plan"`
	AcceptanceCriteria []string  `json:"acceptance_criteria"`
	Refs               []Ref     `json:"refs"`
	Messages           []Message `json:"messages"`
	Approvers          []string  `json:"approvers"`
	// ApprovalsInWords are the Approvals that an agent carried out on the
	// approver's own words (ADR 0049); empty from a bfc without it.
	ApprovalsInWords []ApprovalInWords `json:"approvals_in_words"`
	// Actions are what the viewer may do now, decided by bfc (bfc-e7ma).
	Actions []Action `json:"actions"`
	// Viewer is the current git author; empty from a bfc without it.
	Viewer Person `json:"viewer"`
}

// ApprovalInWords is an Approval that an agent carried out: who gave it, the
// harness, and the words that asked for it.
type ApprovalInWords struct {
	Email string `json:"email"`
	Agent string `json:"agent"`
	Words string `json:"words"`
}

// Action is an action of bfc show --json: whether the viewer may take it
// now and, when not, why.
type Action struct {
	Name    string `json:"name"`
	Allowed bool   `json:"allowed"`
	Reason  string `json:"reason"`
}

// BfcStatus says whether bfc can be run and its version, or why not.
type BfcStatus struct {
	Found      bool   `json:"found"`
	Version    string `json:"version"`
	Error      string `json:"error"`
	InstallURL string `json:"installURL"`
}

// settings are kept between starts of the app.
type settings struct {
	Repository string `json:"repository"`
	// TasksPaneHidden is set while the Tasks pane is hidden; the pane is
	// open the first time.
	TasksPaneHidden bool `json:"tasks_pane_hidden,omitempty"`
}

// Service is bound to the frontend.
type Service struct {
	bfc          *bfccli.Runner
	settingsPath string
	// settingsMu lets one change of the settings read and write at a time.
	settingsMu sync.Mutex
	choose     func() (string, error)
	sync       syncLoop
	work       workReader
	turns      turns
	firstmate  firstmate
}

// New returns the service that runs bfc with r (nil when bfc was not
// found), keeps its settings in the file settingsPath and asks for a folder
// with choose.
func New(r *bfccli.Runner, settingsPath string, choose func() (string, error)) *Service {
	s := &Service{bfc: r, settingsPath: settingsPath, choose: choose}
	s.sync.interval = SyncInterval
	s.sync.focused = true
	s.sync.run = s.runSync
	s.work.interval, s.work.mergeInterval = WorkInterval, MergeInterval
	s.firstmate.auto = true
	s.firstmate.wakeAfter = wakeShownAfter
	return s
}

// SettingsPath is settings.json in the BeforeCode folder of the user's
// config directory.
func SettingsPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "BeforeCode", "settings.json"), nil
}

// Bfc reports the version of bfc, or that it was not found and where to
// get it.
func (s *Service) Bfc() BfcStatus {
	st := BfcStatus{InstallURL: InstallURL}
	v, err := bfccli.JSON[struct {
		Version string `json:"version"`
	}](context.Background(), s.bfc, "", "version", "--json")
	switch {
	case errors.Is(err, bfccli.ErrNotFound):
		st.Error = err.Error() + "."
	case err != nil:
		st.Error = err.Error()
	default:
		st.Found, st.Version = true, v.Version
	}
	return st
}

// LastRepository is the repository chosen last, or "".
func (s *Service) LastRepository() string { return s.settings().Repository }

// TasksPaneOpen says whether the person last left the Tasks pane open.
func (s *Service) TasksPaneOpen() bool { return !s.settings().TasksPaneHidden }

// SetTasksPaneOpen keeps whether the Tasks pane is open for the next start.
func (s *Service) SetTasksPaneOpen(open bool) error {
	return s.changeSettings(func(st *settings) { st.TasksPaneHidden = !open })
}

// settings reads the kept settings; missing or unreadable ones are empty.
func (s *Service) settings() settings {
	var st settings
	data, err := os.ReadFile(s.settingsPath)
	if err != nil || json.Unmarshal(data, &st) != nil {
		return settings{}
	}
	return st
}

// ChooseRepository asks for a folder and remembers it for the next start.
// It returns "" when the person cancelled.
func (s *Service) ChooseRepository() (string, error) {
	dir, err := s.choose()
	if err != nil || dir == "" {
		return "", err
	}
	return dir, s.remember(dir)
}

func (s *Service) remember(dir string) error {
	return s.changeSettings(func(st *settings) { st.Repository = dir })
}

// changeSettings changes one setting and keeps the others.
func (s *Service) changeSettings(change func(*settings)) error {
	s.settingsMu.Lock()
	defer s.settingsMu.Unlock()
	st := s.settings()
	change(&st)
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.settingsPath), 0o755); err != nil {
		return err
	}
	return os.WriteFile(s.settingsPath, data, 0o644)
}

// Plans lists the plans of the repository in dir as bfc list --json does,
// in its order. An error carries bfc's own text.
func (s *Service) Plans(dir string) ([]Plan, error) {
	plans, err := bfccli.JSON[[]Plan](context.Background(), s.bfc, dir, "list", "--json")
	if err != nil {
		return nil, err
	}
	if plans == nil {
		plans = []Plan{}
	}
	return plans, nil
}

// Plan reads one plan of the repository in dir with bfc show --json.
func (s *Service) Plan(dir, id string) (PlanDetail, error) {
	return bfccli.JSON[PlanDetail](context.Background(), s.bfc, dir, "show", id, "--json")
}
