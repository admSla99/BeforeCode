package config_test

import (
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/admSla99/BeforeCode/internal/config"
	"github.com/admSla99/BeforeCode/internal/core"
)

func TestParseReadsAVersionOneFile(t *testing.T) {
	got, err := config.Parse([]byte(`version: 1
approval:
  required_approvals: 2
sync:
  enabled: true
  remote: upstream
`))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	want := config.Config{RequiredApprovals: 2, SyncEnabled: true, Remote: "upstream"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Parse = %+v, want %+v", got, want)
	}
}

func TestParseRejectsInvalidFilesNamingTheProblem(t *testing.T) {
	cases := map[string]struct{ yaml, want string }{
		"unknown key": {
			"version: 1\napproval:\n  required_approvals: 1\n  approvers: 2\nsync:\n  enabled: false\n",
			"approvers",
		},
		"newer version": {
			"version: 12\napproval:\n  required_approvals: 1\nsync:\n  enabled: false\n",
			"run bfc update",
		},
		"missing version": {
			"approval:\n  required_approvals: 1\nsync:\n  enabled: false\n",
			"version",
		},
		"zero approvals before version 4": {
			"version: 3\napproval:\n  required_approvals: 0\nsync:\n  enabled: false\n",
			"needs version 4",
		},
		"negative approvals": {
			"version: 4\napproval:\n  required_approvals: -1\nsync:\n  enabled: false\n",
			"required_approvals",
		},
		"missing approvals": {
			"version: 1\nsync:\n  enabled: false\n",
			"required_approvals",
		},
		"missing sync.enabled": {
			"version: 1\napproval:\n  required_approvals: 1\nsync:\n  remote: origin\n",
			"sync.enabled",
		},
		"sync on without remote": {
			"version: 1\napproval:\n  required_approvals: 1\nsync:\n  enabled: true\n",
			"sync.remote",
		},
		"sync off with remote": {
			"version: 1\napproval:\n  required_approvals: 1\nsync:\n  enabled: false\n  remote: origin\n",
			"sync.remote",
		},
		"interval in version 1": {
			"version: 1\napproval:\n  required_approvals: 1\nsync:\n  enabled: true\n  remote: origin\n  interval: 30\n",
			"version 2",
		},
		"interval too short": {
			"version: 2\napproval:\n  required_approvals: 1\nsync:\n  enabled: true\n  remote: origin\n  interval: 2\n",
			"sync.interval",
		},
		"interval too long": {
			"version: 2\napproval:\n  required_approvals: 1\nsync:\n  enabled: true\n  remote: origin\n  interval: 7200\n",
			"sync.interval",
		},
		"interval with sync off": {
			"version: 2\napproval:\n  required_approvals: 1\nsync:\n  enabled: false\n  interval: 30\n",
			"sync.interval",
		},
		"claude in version 2": {
			"version: 2\napproval:\n  required_approvals: 1\nsync:\n  enabled: false\nclaude:\n  command: claude\n",
			"version 3",
		},
		"empty claude.command": {
			"version: 3\napproval:\n  required_approvals: 1\nsync:\n  enabled: false\nclaude:\n  command: \"\"\n",
			"claude.command",
		},
		"claude.enforce not a boolean": {
			"version: 3\napproval:\n  required_approvals: 1\nsync:\n  enabled: false\nclaude:\n  enforce: maybe\n",
			"config",
		},
		"unknown claude key": {
			"version: 3\napproval:\n  required_approvals: 1\nsync:\n  enabled: false\nclaude:\n  model: opus\n",
			"model",
		},
		"check in version 4": {
			"version: 4\napproval:\n  required_approvals: 1\nsync:\n  enabled: false\ncheck:\n  required: true\n",
			"version 5",
		},
		"check.run unknown": {
			"version: 5\napproval:\n  required_approvals: 1\nsync:\n  enabled: false\ncheck:\n  run: always\n",
			"check.run must be manual or auto",
		},
		"check.required not a boolean": {
			"version: 5\napproval:\n  required_approvals: 1\nsync:\n  enabled: false\ncheck:\n  required: maybe\n",
			"check.required must be true or false",
		},
		"unknown check key": {
			"version: 5\napproval:\n  required_approvals: 1\nsync:\n  enabled: false\ncheck:\n  when: push\n",
			"when",
		},
		// Plan bfc-1qqj AC-10.
		"done in version 5": {
			"version: 5\napproval:\n  required_approvals: 1\nsync:\n  enabled: false\ndone:\n  on_merge: auto\n",
			"the done section needs version 6",
		},
		"done.on_merge unknown": {
			"version: 6\napproval:\n  required_approvals: 1\nsync:\n  enabled: false\ndone:\n  on_merge: always\n",
			"done.on_merge must be offer or auto",
		},
		"unknown done key": {
			"version: 6\napproval:\n  required_approvals: 1\nsync:\n  enabled: false\ndone:\n  when: merged\n",
			"when",
		},
		// Plan bfc-94vc AC-5.
		"exempt in version 6": {
			"version: 6\napproval:\n  required_approvals: 1\nsync:\n  enabled: false\nclaude:\n  exempt: [docs/]\n",
			"claude.exempt needs version 7",
		},
		"exempt empty entry": {
			"version: 7\napproval:\n  required_approvals: 1\nsync:\n  enabled: false\nclaude:\n  exempt: [docs/, \"\"]\n",
			`claude.exempt entry ""`,
		},
		"exempt absolute": {
			"version: 7\napproval:\n  required_approvals: 1\nsync:\n  enabled: false\nclaude:\n  exempt: [/docs/]\n",
			`claude.exempt entry "/docs/"`,
		},
		"exempt drive letter": {
			"version: 7\napproval:\n  required_approvals: 1\nsync:\n  enabled: false\nclaude:\n  exempt: [\"C:/docs\"]\n",
			`claude.exempt entry "C:/docs"`,
		},
		"exempt dot dot": {
			"version: 7\napproval:\n  required_approvals: 1\nsync:\n  enabled: false\nclaude:\n  exempt: [docs/../cmd]\n",
			`claude.exempt entry "docs/../cmd"`,
		},
		"exempt backslash": {
			"version: 7\napproval:\n  required_approvals: 1\nsync:\n  enabled: false\nclaude:\n  exempt: ['docs\\guide.md']\n",
			`claude.exempt entry "docs\\guide.md"`,
		},
		"exempt unclosed bracket": {
			"version: 7\napproval:\n  required_approvals: 1\nsync:\n  enabled: false\nclaude:\n  exempt: [\"docs/[ab.md\"]\n",
			`claude.exempt entry "docs/[ab.md"`,
		},
		"exempt not a list": {
			"version: 7\napproval:\n  required_approvals: 1\nsync:\n  enabled: false\nclaude:\n  exempt: {docs: true}\n",
			"exempt",
		},
		"not yaml": {"version: [", "config"},
		"empty":    {"", "version"},
	}
	for name, c := range cases {
		_, err := config.Parse([]byte(c.yaml))
		if err == nil {
			t.Errorf("%s: Parse succeeded", name)
			continue
		}
		if !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: error %q does not mention %q", name, err, c.want)
		}
	}
}

func TestRenderedFileParsesBackAndExplainsItself(t *testing.T) {
	for _, c := range []config.Config{
		{RequiredApprovals: 1, SyncEnabled: true, Remote: "origin", ClaudeCommand: "claude"},
		{RequiredApprovals: 1, SyncEnabled: true, Remote: "origin", SyncInterval: 45 * time.Second, ClaudeCommand: "claude"},
		{RequiredApprovals: 3, SyncEnabled: false, ClaudeCommand: "claude"},
		{RequiredApprovals: 0, SyncEnabled: false, ClaudeCommand: "claude"},
		{RequiredApprovals: 1, SyncEnabled: false, ClaudeCommand: "/opt/claude code/bin/claude", EnforceOff: true},
		{RequiredApprovals: 1, SyncEnabled: false, ClaudeCommand: "claude", CheckRequired: true},
		{RequiredApprovals: 1, SyncEnabled: false, ClaudeCommand: "claude", CheckRun: config.CheckAuto},
		{RequiredApprovals: 1, SyncEnabled: false, ClaudeCommand: "claude", CheckRequired: true, CheckRun: config.CheckAuto},
		{RequiredApprovals: 1, SyncEnabled: false, ClaudeCommand: "claude", OnMerge: config.DoneOffer},
		{RequiredApprovals: 1, SyncEnabled: false, ClaudeCommand: "claude", OnMerge: config.DoneAuto},
		{RequiredApprovals: 1, SyncEnabled: false, ClaudeCommand: "claude", Exempt: []string{"docs/", "**/*.md", "a b/[xy].txt"}},
	} {
		data := config.Render(c)
		got, err := config.Parse(data)
		if err != nil {
			t.Fatalf("Parse(Render(%+v)): %v\n%s", c, err, data)
		}
		if !reflect.DeepEqual(got, c) {
			t.Errorf("round trip of %+v gave %+v", c, got)
		}
		if !strings.Contains(string(data), "# ") {
			t.Errorf("rendered file has no comments:\n%s", data)
		}
	}
}

// required_approvals: 0 is self-approval (ADR 0016), from version 4.
func TestParseReadsSelfApprovalInVersionFour(t *testing.T) {
	got, err := config.Parse([]byte("version: 4\napproval:\n  required_approvals: 0\nsync:\n  enabled: false\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got.RequiredApprovals != 0 {
		t.Errorf("RequiredApprovals = %d, want 0", got.RequiredApprovals)
	}
	if data := config.Render(got); !strings.Contains(string(data), "version: 11\n") {
		t.Errorf("Render does not write version 11:\n%s", data)
	}
}

func TestParseReadsVersionTwoWithASyncInterval(t *testing.T) {
	got, err := config.Parse([]byte("version: 2\napproval:\n  required_approvals: 1\nsync:\n  enabled: true\n  remote: origin\n  interval: 30\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got.SyncInterval != 30*time.Second || got.Interval() != 30*time.Second {
		t.Errorf("interval = %v, %v; want 30s", got.SyncInterval, got.Interval())
	}
}

func TestTheSyncIntervalDefaultsTo15Seconds(t *testing.T) {
	for _, v := range []string{"1", "2"} {
		got, err := config.Parse([]byte("version: " + v + "\napproval:\n  required_approvals: 1\nsync:\n  enabled: true\n  remote: origin\n"))
		if err != nil {
			t.Fatal(err)
		}
		if got.SyncInterval != 0 || got.Interval() != config.DefaultSyncInterval || config.DefaultSyncInterval != 15*time.Second {
			t.Errorf("version %s: interval = %v, Interval() = %v", v, got.SyncInterval, got.Interval())
		}
	}
}

func TestRenderWritesTheCurrentVersion(t *testing.T) {
	data := string(config.Render(config.Config{RequiredApprovals: 1, SyncEnabled: true, Remote: "origin", SyncInterval: 15 * time.Second}))
	for _, want := range []string{"version: 11\n", "interval: 15\n", "claude:\n", "  command: claude\n", "  enforce: true\n"} {
		if !strings.Contains(data, want) {
			t.Errorf("rendered file has no %q:\n%s", want, data)
		}
	}
}

func TestParseReadsVersionThreeWithAClaudeSection(t *testing.T) {
	t.Parallel()
	got, err := config.Parse([]byte("version: 3\napproval:\n  required_approvals: 1\nsync:\n  enabled: false\nclaude:\n  command: /opt/bin/claude-2\n  enforce: false\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got.Command() != "/opt/bin/claude-2" || got.Enforce() {
		t.Errorf("Command() = %q, Enforce() = %t; want /opt/bin/claude-2, false", got.Command(), got.Enforce())
	}
}

func TestTheClaudeSectionDefaultsToClaudeAndEnforce(t *testing.T) {
	t.Parallel()
	for _, src := range []string{
		"version: 1\napproval:\n  required_approvals: 1\nsync:\n  enabled: false\n",
		"version: 3\napproval:\n  required_approvals: 1\nsync:\n  enabled: false\n",
		"version: 3\napproval:\n  required_approvals: 1\nsync:\n  enabled: false\nclaude:\n  command: claude\n",
	} {
		got, err := config.Parse([]byte(src))
		if err != nil {
			t.Fatal(err)
		}
		if got.Command() != "claude" || !got.Enforce() {
			t.Errorf("Command() = %q, Enforce() = %t; want claude, true\n%s", got.Command(), got.Enforce(), src)
		}
	}
}

// The check section (version 5, plan bfc-6ds2): missing means a check that
// is neither required nor started on its own, as before.
func TestTheCheckSectionDefaultsToNotRequiredAndManual(t *testing.T) {
	t.Parallel()
	for _, src := range []string{
		"version: 4\napproval:\n  required_approvals: 1\nsync:\n  enabled: false\n",
		"version: 5\napproval:\n  required_approvals: 1\nsync:\n  enabled: false\n",
		"version: 5\napproval:\n  required_approvals: 1\nsync:\n  enabled: false\ncheck: {}\n",
		"version: 5\napproval:\n  required_approvals: 1\nsync:\n  enabled: false\ncheck:\n  required: false\n  run: manual\n",
	} {
		got, err := config.Parse([]byte(src))
		if err != nil {
			t.Fatal(err)
		}
		if got.CheckRequired || got.AutoCheck() {
			t.Errorf("CheckRequired = %t, AutoCheck() = %t; want false, false\n%s", got.CheckRequired, got.AutoCheck(), src)
		}
	}
}

func TestParseReadsARequiredAutomaticCheck(t *testing.T) {
	t.Parallel()
	got, err := config.Parse([]byte("version: 5\napproval:\n  required_approvals: 1\nsync:\n  enabled: false\ncheck:\n  required: true\n  run: auto\n"))
	if err != nil {
		t.Fatal(err)
	}
	if !got.CheckRequired || !got.AutoCheck() {
		t.Errorf("CheckRequired = %t, AutoCheck() = %t; want true, true", got.CheckRequired, got.AutoCheck())
	}
}

// A config without a check renders without the section, so bfc init writes
// nothing new.
func TestRenderWritesTheCheckSectionOnlyWhenSet(t *testing.T) {
	t.Parallel()
	plain := string(config.Render(config.Config{RequiredApprovals: 1}))
	if strings.Contains(plain, "check:") {
		t.Errorf("rendered file without a check has a check section:\n%s", plain)
	}
	set := string(config.Render(config.Config{RequiredApprovals: 1, CheckRequired: true, CheckRun: config.CheckAuto}))
	for _, want := range []string{"check:\n", "  required: true\n", "  run: auto\n"} {
		if !strings.Contains(set, want) {
			t.Errorf("rendered file has no %q:\n%s", want, set)
		}
	}
}

// The done section (version 6, plan bfc-1qqj AC-3, AC-10): missing means
// bfc offers done when the pull requests are merged and never takes it on
// its own.
func TestTheDoneSectionDefaultsToOffer(t *testing.T) {
	t.Parallel()
	for _, src := range []string{
		"version: 5\napproval:\n  required_approvals: 1\nsync:\n  enabled: false\n",
		"version: 6\napproval:\n  required_approvals: 1\nsync:\n  enabled: false\n",
		"version: 6\napproval:\n  required_approvals: 1\nsync:\n  enabled: false\ndone: {}\n",
		"version: 6\napproval:\n  required_approvals: 1\nsync:\n  enabled: false\ndone:\n  on_merge: offer\n",
	} {
		got, err := config.Parse([]byte(src))
		if err != nil {
			t.Fatal(err)
		}
		if got.DoneOnMerge() != config.DoneOffer || got.AutoDone() {
			t.Errorf("DoneOnMerge() = %q, AutoDone() = %t; want offer, false\n%s", got.DoneOnMerge(), got.AutoDone(), src)
		}
	}
}

func TestParseReadsAutomaticDone(t *testing.T) {
	t.Parallel()
	got, err := config.Parse([]byte("version: 6\napproval:\n  required_approvals: 1\nsync:\n  enabled: false\ndone:\n  on_merge: auto\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got.DoneOnMerge() != config.DoneAuto || !got.AutoDone() {
		t.Errorf("DoneOnMerge() = %q, AutoDone() = %t; want auto, true", got.DoneOnMerge(), got.AutoDone())
	}
}

// A config without on_merge renders without the done section.
func TestRenderWritesTheDoneSectionOnlyWhenSet(t *testing.T) {
	t.Parallel()
	if plain := string(config.Render(config.Config{RequiredApprovals: 1})); strings.Contains(plain, "done:") {
		t.Errorf("rendered file without on_merge has a done section:\n%s", plain)
	}
	set := string(config.Render(config.Config{RequiredApprovals: 1, OnMerge: config.DoneAuto}))
	for _, want := range []string{"\ndone:\n", "  on_merge: auto\n"} {
		if !strings.Contains(set, want) {
			t.Errorf("rendered file has no %q:\n%s", want, set)
		}
	}
}

// claude.exempt (version 7, plan bfc-94vc): the paths the PreToolUse hook
// allows without a plan, in the order written.
func TestParseReadsTheExemptPaths(t *testing.T) {
	t.Parallel()
	got, err := config.Parse([]byte("version: 7\napproval:\n  required_approvals: 1\nsync:\n  enabled: false\nclaude:\n  exempt:\n    - docs/\n    - \"**/*.md\"\n"))
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"docs/", "**/*.md"}; !reflect.DeepEqual(got.Exempt, want) {
		t.Errorf("Exempt = %q, want %q", got.Exempt, want)
	}
}

// Plan bfc-94vc AC-6, AC-10: without the key nothing is exempt, and the
// rendered file has no exempt key.
func TestRenderWritesTheExemptPathsOnlyWhenSet(t *testing.T) {
	t.Parallel()
	plain := config.Config{RequiredApprovals: 1}
	if data := string(config.Render(plain)); strings.Contains(data, "exempt") {
		t.Errorf("rendered file without exempt paths names them:\n%s", data)
	}
	if plain.Exempted("docs/guide.md", false) {
		t.Error("a config without claude.exempt exempts docs/guide.md")
	}
	set := string(config.Render(config.Config{RequiredApprovals: 1, Exempt: []string{"docs/"}}))
	for _, want := range []string{"  exempt:\n", "    - docs/\n"} {
		if !strings.Contains(set, want) {
			t.Errorf("rendered file has no %q:\n%s", want, set)
		}
	}
}

// Issue #251 AC-1, ADR 0041: claude.models needs version 8 and names its key
// in every refusal.
func TestParseReadsClaudeModelsInOrder(t *testing.T) {
	got, err := config.Parse([]byte("version: 8\napproval:\n  required_approvals: 1\nsync:\n  enabled: false\nclaude:\n  models: [sonnet, opus]\n"))
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"sonnet", "opus"}; !slices.Equal(got.Models, want) {
		t.Errorf("Models = %q, want %q", got.Models, want)
	}
	if got.Model() != "sonnet" {
		t.Errorf("Model = %q, want the first model of the list", got.Model())
	}
	// ADR 0040: the Change review runs on the strongest model, the last.
	if got.StrongestModel() != "opus" {
		t.Errorf("StrongestModel = %q, want the last model of the list", got.StrongestModel())
	}
	again, err := config.Parse(config.Render(got))
	if err != nil || !slices.Equal(again.Models, got.Models) {
		t.Errorf("Render then Parse = %q, %v; want %q", again.Models, err, got.Models)
	}
}

func TestWithoutClaudeModelsNoModelIsNamed(t *testing.T) {
	got, err := config.Parse([]byte("version: 8\napproval:\n  required_approvals: 1\nsync:\n  enabled: false\nclaude:\n  enforce: true\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got.Model() != "" || got.StrongestModel() != "" || got.Models != nil {
		t.Errorf("Model = %q, Strongest = %q, Models = %q; want none", got.Model(), got.StrongestModel(), got.Models)
	}
}

func TestParseRefusesBadClaudeModels(t *testing.T) {
	const head = "approval:\n  required_approvals: 1\nsync:\n  enabled: false\nclaude:\n"
	for name, c := range map[string]struct{ data, want string }{
		"version 7":   {"version: 7\n" + head + "  models: [sonnet]\n", "claude.models needs version 8"},
		"empty list":  {"version: 8\n" + head + "  models: []\n", "claude.models must not be empty"},
		"empty name":  {"version: 8\n" + head + "  models: [sonnet, \"\"]\n", "claude.models must not have an empty model name"},
		"blank name":  {"version: 8\n" + head + "  models: [\"  \"]\n", "claude.models must not have an empty model name"},
		"not a list":  {"version: 8\n" + head + "  models: sonnet\n", "claude.models must be a list"},
		"not strings": {"version: 8\n" + head + "  models: [4]\n", "claude.models entry"},
		"null":        {"version: 8\n" + head + "  models:\n", "claude.models"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := config.Parse([]byte(c.data))
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("Parse error = %v, want %q", err, c.want)
			}
		})
	}
}

// Issue #256 AC-4, ADR 0042: gate.allow and gate.model need version 9.
func TestParseReadsTheGateSection(t *testing.T) {
	const head = "version: 9\napproval:\n  required_approvals: 1\nsync:\n  enabled: false\n"
	got, err := config.Parse([]byte(head + "claude:\n  models: [haiku, opus]\ngate:\n  allow: [make test, git status]\n  model: sonnet\n"))
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"make test", "git status"}; !slices.Equal(got.GateAllow(), want) {
		t.Errorf("GateAllow = %q, want %q", got.GateAllow(), want)
	}
	if got.GateReviewer() != "sonnet" {
		t.Errorf("GateReviewer = %q, want gate.model", got.GateReviewer())
	}
	again, err := config.Parse(config.Render(got))
	if err != nil || !slices.Equal(again.Allow, got.Allow) || again.GateModel != "sonnet" {
		t.Errorf("Render then Parse = %q, %q, %v; want %q, sonnet", again.Allow, again.GateModel, err, got.Allow)
	}

	unset, err := config.Parse([]byte(head + "claude:\n  models: [haiku, opus]\n"))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(unset.GateAllow(), config.DefaultGateAllow) || unset.GateReviewer() != "haiku" {
		t.Errorf("unset: GateAllow = %q, GateReviewer = %q; want the default list and the first of claude.models", unset.GateAllow(), unset.GateReviewer())
	}

	none, err := config.Parse([]byte(head + "gate:\n  allow: []\n"))
	if err != nil || none.GateAllow() == nil || len(none.GateAllow()) != 0 {
		t.Errorf("an empty gate.allow = %q, %v; want an empty list that replaces the default", none.GateAllow(), err)
	}
	if again, err := config.Parse(config.Render(none)); err != nil || len(again.GateAllow()) != 0 {
		t.Errorf("Render then Parse of an empty gate.allow = %q, %v", again.GateAllow(), err)
	}
}

func TestParseRefusesBadGate(t *testing.T) {
	const tail = "approval:\n  required_approvals: 1\nsync:\n  enabled: false\ngate:\n"
	for name, c := range map[string]struct{ data, want string }{
		"version 8":   {"version: 8\n" + tail + "  allow: [go test]\n", "the gate section needs version 9"},
		"empty name":  {"version: 9\n" + tail + "  allow: [\"\"]\n", "gate.allow must not have an empty prefix"},
		"not a list":  {"version: 9\n" + tail + "  allow: go test\n", "gate.allow must be a list"},
		"not strings": {"version: 9\n" + tail + "  allow: [4]\n", "gate.allow entry"},
		"empty model": {"version: 9\n" + tail + "  model: \"\"\n", "gate.model must not be empty"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := config.Parse([]byte(c.data))
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("Parse error = %v, want %q", err, c.want)
			}
		})
	}
}

// Issue #232 AC-1: rigor is the repository's default level, from version 10.
func TestParseReadsTheDefaultRigor(t *testing.T) {
	const head = "approval:\n  required_approvals: 1\nsync:\n  enabled: false\n"
	got, err := config.Parse([]byte("version: 11\n" + head + "rigor: careful\n"))
	if err != nil || got.Rigor != core.RigorCareful {
		t.Fatalf("Rigor = %q, %v; want careful", got.Rigor, err)
	}
	again, err := config.Parse(config.Render(got))
	if err != nil || again.Rigor != core.RigorCareful {
		t.Errorf("Render then Parse: Rigor = %q, %v; want careful", again.Rigor, err)
	}
	unset, err := config.Parse([]byte("version: 11\n" + head))
	if err != nil || unset.Rigor != "" {
		t.Errorf("unset: Rigor = %q, %v; want none", unset.Rigor, err)
	}
	if strings.Contains(string(config.Render(unset)), "rigor") {
		t.Errorf("Render writes a rigor that was not set:\n%s", config.Render(unset))
	}
}

func TestParseRefusesBadRigor(t *testing.T) {
	const tail = "approval:\n  required_approvals: 1\nsync:\n  enabled: false\n"
	for name, c := range map[string]struct{ data, want string }{
		"version 9":  {"version: 9\n" + tail + "rigor: careful\n", "rigor needs version 10"},
		"unknown":    {"version: 11\n" + tail + "rigor: strict\n", `rigor must be quick, default or careful, not "strict"`},
		"not a name": {"version: 11\n" + tail + "rigor: 3\n", `rigor must be quick, default or careful, not "3"`},
		"empty":      {"version: 11\n" + tail + "rigor: \"\"\n", "rigor must be quick, default or careful"},
		"a list":     {"version: 11\n" + tail + "rigor: [quick]\n", "rigor must be quick, default or careful"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := config.Parse([]byte(c.data))
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("Parse error = %v, want %q", err, c.want)
			}
		})
	}
}
