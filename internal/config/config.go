// Package config reads and writes .beforecode/config.yaml as specified in
// docs/adr/0003-config-file-v1.md (versions 1 to 11). It works on bytes only.
package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"

	"github.com/admSla99/BeforeCode/internal/core"
)

// Path is where the config file lives, relative to the repository root.
const Path = ".beforecode/config.yaml"

// Version is the config version this binary writes. It also reads every
// older version.
const Version = 11

// The values of check.run (version 5, ADR 0035).
const (
	// CheckManual: a plan check runs only when someone asks for it.
	CheckManual = "manual"
	// CheckAuto: bfc starts a plan check after a non-interactive run and
	// offers one when bfc done finds it missing.
	CheckAuto = "auto"
)

// The values of done.on_merge (version 6, plan bfc-1qqj).
const (
	// DoneOffer: when every counted pull request of a plan is merged, bfc
	// offers done and a person confirms it.
	DoneOffer = "offer"
	// DoneAuto: bfc takes done on its own after a sync.
	DoneAuto = "auto"
)

// DefaultClaudeCommand is the command that starts Claude Code when
// claude.command is not set.
const DefaultClaudeCommand = "claude"

// DefaultSyncInterval is the time between background syncs in the TUI when
// sync.interval is not set.
const DefaultSyncInterval = 15 * time.Second

// The bounds of sync.interval, in seconds.
const (
	minSyncInterval = 5
	maxSyncInterval = 3600
)

// Config is the content of .beforecode/config.yaml.
type Config struct {
	// RunParallel limits simultaneous Task sessions; zero uses the default of two.
	RunParallel int
	// RequiredApprovals is the Approval policy: how many Approvals by people
	// other than the plan author a Plan needs. 0 is self-approval (ADR
	// 0016): one Approval, which may be the author's own.
	RequiredApprovals int
	// SyncEnabled is false in Local mode.
	SyncEnabled bool
	// Remote is the name of the git remote that receives the plans ref. It
	// is set exactly when SyncEnabled is true.
	Remote string
	// SyncInterval is sync.interval: the time between background syncs in
	// the TUI. Zero means not set; use Interval.
	SyncInterval time.Duration
	// ClaudeCommand is claude.command: the command that starts Claude Code.
	// Empty means not set; use Command.
	ClaudeCommand string
	// EnforceOff is claude.enforce: false. The PreToolUse hook then allows
	// edits without an approved plan (ADR 0011).
	EnforceOff bool
	// CheckRequired is check.required: bfc done refuses a plan whose pull
	// requests have no passing plan check (ADR 0035).
	CheckRequired bool
	// CheckRun is check.run: CheckManual or CheckAuto. Empty means not
	// set, which is CheckManual.
	CheckRun string
	// OnMerge is done.on_merge: DoneOffer or DoneAuto. Empty means not
	// set; use DoneOnMerge.
	OnMerge string
	// Exempt is claude.exempt (version 7, plan bfc-94vc): the globs of the
	// paths the PreToolUse hook allows without a plan, in the order
	// written. Use Exempted.
	Exempt []string
	// Models is claude.models (version 8, ADR 0041): the models from the
	// one that runs Tasks to stronger ones. Empty means not set; use Model.
	Models []string
	// Allow is gate.allow (version 9, ADR 0042): the command prefixes that
	// the shell gate lets run without a reviewer model. nil means not set,
	// an empty list allows nothing; use GateAllow.
	Allow []string
	// GateModel is gate.model: the model that judges the other commands.
	// Empty means not set; use GateReviewer.
	GateModel string
	// Rigor is the default rigor (version 10, issue #232): the level of a
	// plan whose Intent sets none. Empty means not set; use
	// core.RigorInForce.
	Rigor core.Rigor
}

// DefaultGateAllow is gate.allow when it is not set (ADR 0042): the command
// prefixes that the shell gate lets run without a reviewer model.
var DefaultGateAllow = []string{"bfc", "git status", "git diff", "git log", "git show", "git add", "git commit", "go build", "go vet", "go test"}

// GateAllow returns the command prefixes that the shell gate lets run at
// once: gate.allow, or DefaultGateAllow when it is not set. A repository's
// own list replaces the default, so an empty list allows nothing.
func (c Config) GateAllow() []string {
	if c.Allow == nil {
		return DefaultGateAllow
	}
	return c.Allow
}

// GateReviewer returns the model that judges the commands outside
// gate.allow: gate.model, or Model when it is not set.
func (c Config) GateReviewer() string {
	if c.GateModel != "" {
		return c.GateModel
	}
	return c.Model()
}

// Model returns the model that bfc starts Claude Code with: the first of
// Models, or "" when it is not set, which names no model.
func (c Config) Model() string {
	if len(c.Models) == 0 {
		return ""
	}
	return c.Models[0]
}

// StrongestModel returns the model of the Change review (ADR 0040): the last
// of Models, or "" when it is not set, which names no model, so that the
// review runs on the model the Tasks ran on.
func (c Config) StrongestModel() string {
	if len(c.Models) == 0 {
		return ""
	}
	return c.Models[len(c.Models)-1]
}

// AutoCheck reports whether bfc starts plan checks on its own: check.run
// is auto.
func (c Config) AutoCheck() bool { return c.CheckRun == CheckAuto }

// DoneOnMerge returns what bfc does when every counted pull request of a
// plan is merged: OnMerge, or DoneOffer when it is not set.
func (c Config) DoneOnMerge() string {
	if c.OnMerge == "" {
		return DoneOffer
	}
	return c.OnMerge
}

// AutoDone reports whether bfc takes done on its own when every counted
// pull request of a plan is merged: done.on_merge is auto.
func (c Config) AutoDone() bool { return c.DoneOnMerge() == DoneAuto }

// Command returns the command that starts Claude Code: ClaudeCommand, or
// DefaultClaudeCommand when it is not set.
func (c Config) Command() string {
	if c.ClaudeCommand == "" {
		return DefaultClaudeCommand
	}
	return c.ClaudeCommand
}

// Enforce reports whether the PreToolUse hook blocks edits without an
// approved plan: claude.enforce, true unless it is set to false.
func (c Config) Enforce() bool { return !c.EnforceOff }

// Interval returns the time between background syncs: SyncInterval, or
// DefaultSyncInterval when it is not set.
func (c Config) Interval() time.Duration {
	if c.SyncInterval == 0 {
		return DefaultSyncInterval
	}
	return c.SyncInterval
}

// file mirrors the YAML layout. Pointers tell a missing key from a zero value.
type file struct {
	Run *struct {
		Parallel *int `yaml:"parallel"`
	} `yaml:"run"`
	Version  *int `yaml:"version"`
	Approval struct {
		RequiredApprovals *int `yaml:"required_approvals"`
	} `yaml:"approval"`
	Sync struct {
		Enabled  *bool   `yaml:"enabled"`
		Remote   *string `yaml:"remote"`
		Interval *int    `yaml:"interval"`
	} `yaml:"sync"`
	Claude *struct {
		Command *string   `yaml:"command"`
		Enforce *bool     `yaml:"enforce"`
		Exempt  yaml.Node `yaml:"exempt"`
		Models  yaml.Node `yaml:"models"`
	} `yaml:"claude"`
	Check *struct {
		Required yaml.Node `yaml:"required"`
		Run      *string   `yaml:"run"`
	} `yaml:"check"`
	Done *struct {
		OnMerge *string `yaml:"on_merge"`
	} `yaml:"done"`
	Gate *struct {
		Allow yaml.Node `yaml:"allow"`
		Model *string   `yaml:"model"`
	} `yaml:"gate"`
	Rigor yaml.Node `yaml:"rigor"`
}

// Parse reads and validates a config file. Unknown keys are errors.
func Parse(data []byte) (Config, error) {
	var f file
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&f); err != nil && !errors.Is(err, io.EOF) {
		return Config{}, fmt.Errorf("%s: %w", Path, err)
	}
	switch {
	case f.Version == nil:
		return Config{}, fmt.Errorf("%s: version is missing", Path)
	case *f.Version > Version:
		return Config{}, fmt.Errorf("%s: version %d is newer than this bfc understands (%d); run bfc update", Path, *f.Version, Version)
	case *f.Version < 1:
		return Config{}, fmt.Errorf("%s: unsupported version %d", Path, *f.Version)
	case f.Approval.RequiredApprovals == nil || *f.Approval.RequiredApprovals < 0:
		return Config{}, fmt.Errorf("%s: approval.required_approvals must be an integer of at least 0", Path)
	case *f.Approval.RequiredApprovals == 0 && *f.Version < 4:
		return Config{}, fmt.Errorf("%s: approval.required_approvals: 0 (self-approval) needs version 4", Path)
	case f.Sync.Enabled == nil:
		return Config{}, fmt.Errorf("%s: sync.enabled is missing", Path)
	case *f.Sync.Enabled && (f.Sync.Remote == nil || *f.Sync.Remote == ""):
		return Config{}, fmt.Errorf("%s: sync.remote is required when sync.enabled is true", Path)
	case !*f.Sync.Enabled && f.Sync.Remote != nil:
		return Config{}, fmt.Errorf("%s: sync.remote must be absent when sync.enabled is false", Path)
	case f.Sync.Interval != nil && *f.Version < 2:
		return Config{}, fmt.Errorf("%s: sync.interval needs version 2", Path)
	case f.Sync.Interval != nil && !*f.Sync.Enabled:
		return Config{}, fmt.Errorf("%s: sync.interval must be absent when sync.enabled is false", Path)
	case f.Sync.Interval != nil && (*f.Sync.Interval < minSyncInterval || *f.Sync.Interval > maxSyncInterval):
		return Config{}, fmt.Errorf("%s: sync.interval must be between %d and %d seconds", Path, minSyncInterval, maxSyncInterval)
	case f.Run != nil && *f.Version < 11:
		return Config{}, fmt.Errorf("%s: run.parallel needs version 11", Path)
	case f.Run != nil && f.Run.Parallel != nil && *f.Run.Parallel < 1:
		return Config{}, fmt.Errorf("%s: run.parallel must be an integer of at least 1", Path)
	case f.Claude != nil && *f.Version < 3:
		return Config{}, fmt.Errorf("%s: the claude section needs version 3", Path)
	case f.Claude != nil && f.Claude.Command != nil && *f.Claude.Command == "":
		return Config{}, fmt.Errorf("%s: claude.command must not be empty", Path)
	case f.Claude != nil && f.Claude.Exempt.Kind != 0 && *f.Version < 7:
		return Config{}, fmt.Errorf("%s: claude.exempt needs version 7", Path)
	case f.Claude != nil && f.Claude.Models.Kind != 0 && *f.Version < 8:
		return Config{}, fmt.Errorf("%s: claude.models needs version 8", Path)
	case f.Gate != nil && *f.Version < 9:
		return Config{}, fmt.Errorf("%s: the gate section needs version 9", Path)
	case f.Gate != nil && f.Gate.Model != nil && strings.TrimSpace(*f.Gate.Model) == "":
		return Config{}, fmt.Errorf("%s: gate.model must not be empty; leave it out to use the first of claude.models", Path)
	case f.Rigor.Kind != 0 && *f.Version < 10:
		return Config{}, fmt.Errorf("%s: rigor needs version 10", Path)
	case f.Done != nil && *f.Version < 6:
		return Config{}, fmt.Errorf("%s: the done section needs version 6", Path)
	case f.Done != nil && f.Done.OnMerge != nil && *f.Done.OnMerge != DoneOffer && *f.Done.OnMerge != DoneAuto:
		return Config{}, fmt.Errorf("%s: done.on_merge must be offer or auto, not %q", Path, *f.Done.OnMerge)
	}
	exempt, err := exemptPaths(f)
	if err != nil {
		return Config{}, err
	}
	models, err := claudeModels(f)
	if err != nil {
		return Config{}, err
	}
	allow, err := gateAllow(f)
	if err != nil {
		return Config{}, err
	}
	required, err := checkRequired(f)
	if err != nil {
		return Config{}, err
	}
	rigor, err := defaultRigor(f)
	if err != nil {
		return Config{}, err
	}
	c := Config{RequiredApprovals: *f.Approval.RequiredApprovals, SyncEnabled: *f.Sync.Enabled}
	if f.Sync.Remote != nil {
		c.Remote = *f.Sync.Remote
	}
	if f.Sync.Interval != nil {
		c.SyncInterval = time.Duration(*f.Sync.Interval) * time.Second
	}
	if f.Claude != nil {
		if f.Claude.Command != nil {
			c.ClaudeCommand = *f.Claude.Command
		}
		c.EnforceOff = f.Claude.Enforce != nil && !*f.Claude.Enforce
		c.Exempt = exempt
		c.Models = models
	}
	if f.Run != nil && f.Run.Parallel != nil {
		c.RunParallel = *f.Run.Parallel
	}
	c.Allow = allow
	c.Rigor = rigor
	if f.Gate != nil && f.Gate.Model != nil {
		c.GateModel = *f.Gate.Model
	}
	c.CheckRequired = required
	if f.Check != nil && f.Check.Run != nil {
		c.CheckRun = *f.Check.Run
	}
	if f.Done != nil && f.Done.OnMerge != nil {
		c.OnMerge = *f.Done.OnMerge
	}
	return c, nil
}

// exemptPaths validates claude.exempt of f and returns its entries, nil
// when there are none. It is read from a node so that a value that is not a
// list of strings gets an error naming the key.
func exemptPaths(f file) ([]string, error) {
	if f.Claude == nil || f.Claude.Exempt.Kind == 0 {
		return nil, nil
	}
	var paths []string
	n := f.Claude.Exempt
	if n.Kind != yaml.SequenceNode || n.Decode(&paths) != nil {
		return nil, fmt.Errorf("%s: claude.exempt must be a list of paths", Path)
	}
	for i, p := range paths {
		if n.Content[i].ShortTag() != "!!str" {
			return nil, fmt.Errorf("%s: claude.exempt entry %q is not a string; quote it", Path, p)
		}
		if err := checkExempt(p); err != nil {
			return nil, fmt.Errorf("%s: claude.exempt entry %q %v", Path, p, err)
		}
	}
	if len(paths) == 0 {
		return nil, nil
	}
	return paths, nil
}

// gateAllow validates gate.allow of f and returns its entries: nil when it
// is not set, an empty list when it is set to []. It is read from a node so
// that a value that is not a list of strings gets an error naming the key.
func gateAllow(f file) ([]string, error) {
	if f.Gate == nil || f.Gate.Allow.Kind == 0 {
		return nil, nil
	}
	n := f.Gate.Allow
	prefixes := []string{}
	if n.Kind != yaml.SequenceNode || n.Decode(&prefixes) != nil {
		return nil, fmt.Errorf("%s: gate.allow must be a list of command prefixes", Path)
	}
	for i, p := range prefixes {
		if n.Content[i].ShortTag() != "!!str" {
			return nil, fmt.Errorf("%s: gate.allow entry %q is not a string; quote it", Path, p)
		}
		if strings.TrimSpace(p) == "" {
			return nil, fmt.Errorf("%s: gate.allow must not have an empty prefix", Path)
		}
	}
	return prefixes, nil
}

// claudeModels validates claude.models of f and returns its entries, nil
// when it is not set. It is read from a node so that a value that is not a
// list of names gets an error naming the key.
func claudeModels(f file) ([]string, error) {
	if f.Claude == nil || f.Claude.Models.Kind == 0 {
		return nil, nil
	}
	n := f.Claude.Models
	var models []string
	if n.Kind != yaml.SequenceNode || n.Decode(&models) != nil {
		return nil, fmt.Errorf("%s: claude.models must be a list of model names", Path)
	}
	if len(models) == 0 {
		return nil, fmt.Errorf("%s: claude.models must not be empty; leave it out to name no model", Path)
	}
	for i, m := range models {
		if n.Content[i].ShortTag() != "!!str" {
			return nil, fmt.Errorf("%s: claude.models entry %q is not a string; quote it", Path, m)
		}
		if strings.TrimSpace(m) == "" {
			return nil, fmt.Errorf("%s: claude.models must not have an empty model name", Path)
		}
	}
	return models, nil
}

// checkRequired validates the check section of f and returns
// check.required. check.required is read from a node so that a value that
// is not a boolean gets an error naming the key and its values.
func checkRequired(f file) (bool, error) {
	if f.Check == nil {
		return false, nil
	}
	if *f.Version < 5 {
		return false, fmt.Errorf("%s: the check section needs version 5", Path)
	}
	if r := f.Check.Run; r != nil && *r != CheckManual && *r != CheckAuto {
		return false, fmt.Errorf("%s: check.run must be manual or auto, not %q", Path, *r)
	}
	n := f.Check.Required
	if n.Kind == 0 {
		return false, nil
	}
	var required bool
	if n.Kind != yaml.ScalarNode || n.ShortTag() != "!!bool" || n.Decode(&required) != nil {
		return false, fmt.Errorf("%s: check.required must be true or false, not %q", Path, n.Value)
	}
	return required, nil
}

// defaultRigor validates rigor of f and returns it, "" when it is not set.
// It is read from a node so that a value that is not one of the three names
// gets an error naming the key and them.
func defaultRigor(f file) (core.Rigor, error) {
	n := f.Rigor
	if n.Kind == 0 {
		return "", nil
	}
	r, err := core.ParseRigor(n.Value)
	if n.Kind != yaml.ScalarNode || n.ShortTag() != "!!str" || err != nil {
		return "", fmt.Errorf("%s: rigor must be quick, default or careful, not %q", Path, n.Value)
	}
	return r, nil
}

// Render writes c as a commented config file.
func Render(c Config) []byte {
	var b bytes.Buffer
	fmt.Fprintf(&b, `# BeforeCode configuration. Change it through a pull request.
version: %d

approval:
  # Approvals by people other than the plan author needed before a plan is approved.
  # 0: the plan author may approve their own plan (self-approval).
  required_approvals: %d

sync:
  # false: plans stay in this clone and are never pushed (bfc init --local).
  enabled: %t
`, Version, c.RequiredApprovals, c.SyncEnabled)
	if c.SyncEnabled {
		fmt.Fprintf(&b, "  # The git remote that receives refs/beforecode/plans. Only when enabled.\n  remote: %s\n", quote(c.Remote))
		if c.SyncInterval != 0 {
			fmt.Fprintf(&b, "  # Seconds between background syncs while the TUI is open (5 to 3600).\n  interval: %d\n", int(c.SyncInterval/time.Second))
		}
	}
	fmt.Fprintf(&b, `
claude:
  # The command that starts Claude Code: a name on PATH or an absolute path.
  command: %s
  # false: the PreToolUse hook allows edits without an approved plan.
  enforce: %t
`, quote(c.Command()), c.Enforce())
	if len(c.Exempt) > 0 {
		b.WriteString("  # Paths edited without a plan: globs from the repository root, ** across directories,\n  # a trailing / for everything under a directory.\n  exempt:\n")
		for _, p := range c.Exempt {
			fmt.Fprintf(&b, "    - %s\n", quote(p))
		}
	}
	if len(c.Models) > 0 {
		b.WriteString("  # Models from the one that runs Tasks to stronger ones. Without the list bfc names no model.\n  models:\n")
		for _, m := range c.Models {
			fmt.Fprintf(&b, "    - %s\n", quote(m))
		}
	}
	if c.Allow != nil || c.GateModel != "" {
		b.WriteString("\ngate:\n")
		if c.Allow != nil {
			b.WriteString("  # Command prefixes that a session bfc started runs at once. Replaces the default list.\n")
			if len(c.Allow) == 0 {
				b.WriteString("  allow: []\n")
			} else {
				b.WriteString("  allow:\n")
				for _, p := range c.Allow {
					fmt.Fprintf(&b, "    - %s\n", quote(p))
				}
			}
		}
		if c.GateModel != "" {
			fmt.Fprintf(&b, "  # The model that judges every other command. Without it, the first of claude.models.\n  model: %s\n", quote(c.GateModel))
		}
	}
	if c.CheckRequired || c.CheckRun != "" {
		fmt.Fprintf(&b, `
check:
  # true: bfc done refuses a plan whose pull requests have no passing plan check.
  required: %t
`, c.CheckRequired)
		if c.CheckRun != "" {
			fmt.Fprintf(&b, "  # manual: a plan check runs when someone asks for it. auto: bfc also starts one.\n  run: %s\n", c.CheckRun)
		}
	}
	if c.Rigor != "" {
		fmt.Fprintf(&b, "\n# The rigor of a plan whose intent.md sets none: quick skips the Change review, default runs it, careful requires a passing one.\nrigor: %s\n", c.Rigor)
	}
	if c.OnMerge != "" {
		fmt.Fprintf(&b, `
done:
  # When every pull request of a plan is merged. offer: bfc offers done. auto: bfc takes it after a sync.
  on_merge: %s
`, c.OnMerge)
	}
	if c.RunParallel != 0 {
		fmt.Fprintf(&b, "\nrun:\n  # Maximum Task sessions at once; Tasks still wait for their after: Tasks.\n  parallel: %d\n", c.Parallel())
	}
	return b.Bytes()
}

// quote returns s as a YAML scalar.
func quote(s string) string {
	out, err := yaml.Marshal(s)
	if err != nil {
		panic(err) // a string always marshals
	}
	return string(bytes.TrimSuffix(out, []byte("\n")))
}

// Parallel returns the Task session limit of ADR 0037.
func (c Config) Parallel() int {
	if c.RunParallel == 0 {
		return 2
	}
	return c.RunParallel
}
