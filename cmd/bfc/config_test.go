package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/admSla99/BeforeCode/internal/agent"
	"github.com/admSla99/BeforeCode/internal/agent/claude"
	"github.com/admSla99/BeforeCode/internal/config"
	"github.com/admSla99/BeforeCode/internal/tui"
)

// rolesConfig is a config of the fake Claude Code with the section roles.
func rolesConfig(t *testing.T, roles string) string {
	t.Helper()
	return "version: 12\napproval:\n  required_approvals: 1\nsync:\n  enabled: false\nclaude:\n  command: '" + fakeClaude(t) + "'\n" + roles
}

// teamRepo is grillRepo with the section roles committed on its default
// branch, beside a .mcp.json with the servers docs and browser.
func teamRepo(t *testing.T, roles string) (dir, short, args string) {
	t.Helper()
	dir, short, _, args = grillRepo(t)
	writeFile(t, filepath.Join(dir, ".beforecode", "config.yaml"), rolesConfig(t, roles))
	writeFile(t, filepath.Join(dir, ".mcp.json"), `{"mcpServers": {"docs": {"command": "docs-server", "args": ["--stdio"]}, "my browser": {"command": "browser"}}}`)
	gitIn(t, dir, "add", "-A")
	gitIn(t, dir, "commit", "-q", "-m", "roles")
	return dir, short, args
}

func personalFile(dir string) string {
	return filepath.Join(dir, ".git", "beforecode", "config.yaml")
}

// started is the last start of the fake Claude Code: the values of each flag.
func started(t *testing.T, args string) map[string][]string {
	t.Helper()
	flags, _, _ := strings.Cut(readFile(t, args), "\n--\n")
	out := map[string][]string{}
	flag := ""
	for _, a := range strings.Split(flags, "\n") {
		if strings.HasPrefix(a, "-") {
			flag = a
			out[flag] = []string{}
			continue
		}
		out[flag] = append(out[flag], a)
	}
	return out
}

func tell(t *testing.T, dir, args string) map[string][]string {
	t.Helper()
	mustBfc(t, dir, "firstmate", "-m", "Explain Payments")
	return started(t, args)
}

func sameList(a, b []string) bool { return len(a) == 0 && len(b) == 0 || slices.Equal(a, b) }

// Plan bfc-p4jw AC-7: the settings of a role reach its session: another
// effort, more tools and only the named servers, both allowed.
func TestTheTeamsSettingsReachTheSession(t *testing.T) {
	t.Parallel()
	dir, short, args := teamRepo(t, "roles:\n  firstmate:\n    effort: high\n    tools: [WebSearch, Read]\n    mcp: [my browser, nosuch]\n  grill:\n    effort: max\n")
	got := tell(t, dir, args)
	if !slices.Equal(got["--effort"], []string{"high"}) || !slices.Equal(got["--tools"], []string{"Bash", "Read", "Grep", "Glob", "WebSearch"}) {
		t.Errorf("effort %q, tools %q", got["--effort"], got["--tools"])
	}
	allowed := got["--allowedTools"]
	if n := len(allowed); n < 2 || !slices.Equal(allowed[n-2:], []string{"WebSearch", "mcp__my_browser"}) {
		t.Errorf("allowed %q, want what the config adds at the end", allowed)
	}
	var mcp struct {
		Servers map[string]struct{ Command string } `json:"mcpServers"`
	}
	if err := json.Unmarshal([]byte(strings.Join(got["--mcp-config"], "\n")), &mcp); err != nil || len(mcp.Servers) != 1 || mcp.Servers["my browser"].Command != "browser" {
		t.Errorf("servers %+v, %v; want only the named one that .mcp.json has", mcp, err)
	}
	if _, err := runTurn(t, grillIn(t, dir), short, tui.GrillTurn{Kind: tui.TurnAsk}); err != nil {
		t.Fatal(err)
	}
	got = started(t, args)
	if !slices.Equal(got["--effort"], []string{"max"}) || got["--mcp-config"] != nil || slices.Contains(got["--tools"], "WebSearch") {
		t.Errorf("the Grill has the settings of another role: %q", got)
	}
}

// Plan bfc-p4jw AC-15: for each key of a role that works for one developer
// the last layer that has it counts, with its whole value.
func TestTheLayersOfARole(t *testing.T) {
	t.Parallel()
	team := config.Role{Effort: "high", Skills: "all", Tools: []string{"WebSearch"}, MCP: []string{"docs"}, Commands: []string{"go test"}}
	own := config.Role{Effort: "low", SkillNames: []string{"mine"}, Tools: []string{}, MCP: []string{"browser"}, AllCommands: true}
	for role, defaults := range roleTable {
		built := config.Role{Effort: defaults.effort, Skills: defaults.skills}
		for name, c := range map[string]struct {
			team, own config.Role
			want      config.Role
			from      layer
		}{
			"built in": {want: built, from: layerBuiltIn},
			"team":     {team: team, want: team, from: layerTeam},
			"personal": {team: team, own: own, want: own, from: layerPersonal},
		} {
			if name == "personal" && !config.PersonalRole(role) {
				c.want, c.from = team, layerTeam
			}
			got, err := settingsOf(role, map[string]config.Role{role: c.team}, map[string]config.Role{role: c.own})
			if err != nil || !reflect.DeepEqual(got.Role, c.want) {
				t.Errorf("%s, %s: %+v, %v; want %+v", role, name, got.Role, err, c.want)
			}
			for _, key := range config.RoleKeys {
				if got.from[key] != c.from {
					t.Errorf("%s, %s: %s comes from %q, want %q", role, name, key, got.from[key], c.from)
				}
			}
		}
		got, _ := settingsOf(role, map[string]config.Role{role: {Effort: "max"}}, map[string]config.Role{role: {Tools: []string{"WebFetch"}}})
		if got.Effort != "max" || got.Skills != defaults.skills || config.PersonalRole(role) != (len(got.Tools) == 1) {
			t.Errorf("%s: a layer replaced a key it does not have: %+v", role, got.Role)
		}
	}
}

// Plan bfc-p4jw AC-16: the team's section counts only from the default
// branch's committed copy, and the developer's own at once and in every
// worktree, without a trace in git status.
func TestWhereASettingCounts(t *testing.T) {
	t.Parallel()
	dir, _, args := teamRepo(t, "roles:\n  firstmate:\n    effort: high\n")
	effort := func(where string) string {
		t.Helper()
		return strings.Join(tell(t, where, args)["--effort"], " ")
	}
	file := filepath.Join(dir, ".beforecode", "config.yaml")
	writeFile(t, file, rolesConfig(t, "roles:\n  firstmate:\n    effort: max\n"))
	if got := effort(dir); got != "high" {
		t.Errorf("an uncommitted section: effort %s, want high", got)
	}
	gitIn(t, dir, "switch", "-q", "-c", "other")
	gitIn(t, dir, "commit", "-qam", "more")
	if got := effort(dir); got != "high" {
		t.Errorf("a section on another branch: effort %s, want high", got)
	}
	wt := filepath.Join(t.TempDir(), "wt")
	gitIn(t, dir, "worktree", "add", "-q", wt)
	mustBfc(t, wt, "config", "set", "firstmate.effort", "xhigh")
	for _, where := range []string{dir, wt} {
		if got := effort(where); got != "xhigh" {
			t.Errorf("the personal setting in %s: effort %s, want xhigh", where, got)
		}
		if got := gitIn(t, where, "status", "--porcelain"); got != "" {
			t.Errorf("git status in %s: %s", where, got)
		}
	}
	mustBfc(t, dir, "config", "unset", "firstmate.effort")
	if got := effort(dir); got != "high" {
		t.Errorf("after unset: effort %s, want the team's", got)
	}
	if _, err := os.Stat(personalFile(dir)); !os.IsNotExist(err) {
		t.Errorf("an empty personal file stays: %v", err)
	}
	gitIn(t, dir, "switch", "-q", "-")
	gitIn(t, dir, "merge", "-q", "other")
	if got := effort(dir); got != "max" {
		t.Errorf("once it is on the default branch: effort %s, want max", got)
	}
}

// Plan bfc-p4jw AC-15: a personal section for a role of the team is an error
// that says so, and the role runs with the team's settings.
func TestAPersonalSectionForATeamRole(t *testing.T) {
	t.Parallel()
	dir, _, _ := teamRepo(t, "roles:\n  task:\n    effort: high\n    mcp: [docs]\n")
	writeFile(t, personalFile(dir), "roles:\n  task:\n    effort: max\n")
	for _, args := range [][]string{{"config"}, {"firstmate", "-m", "Hi"}, {"doctor"}} {
		if out, err := bfcIn(t, dir, args...); err == nil || !strings.Contains(out, "roles.task") || !strings.Contains(out, "team setting") {
			t.Errorf("bfc %s: %v\n%s", args, err, out)
		}
	}
	cmd := newRootCmd("dev")
	cmd.SetContext(inPlace(t, dir))
	s, err := openStore(cmd)
	if err != nil {
		t.Fatal(err)
	}
	r, err := loadRole(t.Context(), s, roleTask)
	if err != nil || r.Effort != "high" {
		t.Fatalf("the Task's settings = %+v, %v; want the team's", r.Role, err)
	}
	if got := r.equip(agent.Task{Effort: ""}); !strings.Contains(got.MCPConfig, "docs-server") || !slices.Contains(got.AllowedTools, "mcp__docs") {
		t.Errorf("the Task has no server of the team: %+v", got)
	}
}

// Plan bfc-p4jw AC-17.
func TestConfigShowsEveryRoleWithTheLayerOfEachValue(t *testing.T) {
	t.Parallel()
	dir, _, _ := teamRepo(t, "roles:\n  firstmate:\n    effort: high\n    tools: [WebSearch]\n  task:\n    mcp: [docs]\n")
	mustBfc(t, dir, "config", "set", "firstmate.skills", "release,notes")
	mustBfc(t, dir, "config", "set", "crewmate.max_cost", "2.5")
	var got struct {
		Roles []struct {
			Role     string
			Personal bool
			Offered  []string `json:"offered_tools"`
			Settings map[string]struct {
				Value any
				From  string
			}
		}
	}
	if err := json.Unmarshal([]byte(mustBfc(t, dir, "config", "--json")), &got); err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, r := range got.Roles {
		names = append(names, r.Role)
		want := map[string][2]any{"effort": {roleTable[r.Role].effort, "built in"}, "skills": {roleTable[r.Role].skills, "built in"}, "tools": {[]any{}, "built in"}, "mcp": {[]any{}, "built in"}}
		switch r.Role {
		case roleFirstmate:
			want["effort"] = [2]any{"high", "team"}
			want["tools"] = [2]any{[]any{"WebSearch"}, "team"}
			want["skills"] = [2]any{[]any{"release", "notes"}, "personal"}
			want["commands"] = [2]any{[]any{}, "built in"}
		case roleCrewmate:
			want["max_cost"] = [2]any{2.5, "personal"}
			want["auto_resume"] = [2]any{"off", "built in"}
		case roleTask:
			want["mcp"] = [2]any{[]any{"docs"}, "team"}
		}
		if r.Personal != config.PersonalRole(r.Role) || !sameList(r.Offered, roleTable[r.Role].tools) || len(r.Settings) != len(want) {
			t.Errorf("%+v", r)
		}
		for key, w := range want {
			if s := r.Settings[key]; !reflect.DeepEqual(s.Value, w[0]) || s.From != w[1] {
				t.Errorf("%s.%s = %v from %s, want %v", r.Role, key, s.Value, s.From, w)
			}
		}
	}
	slices.Sort(names)
	all := usageRoles(t)
	slices.Sort(all)
	if !slices.Equal(names, all) {
		t.Errorf("roles = %q, want %q", names, all)
	}
	text := mustBfc(t, dir, "config")
	for _, want := range []string{"high", "Bash, Read, Grep, Glob, WebSearch", "release, notes", "personal", "team", "built in", "plan-check", "$2.50"} {
		if !strings.Contains(text, want) {
			t.Errorf("bfc config lacks %q:\n%s", want, text)
		}
	}
}

// Plan bfc-p4jw AC-17: set and unset change only the personal file, and
// refuse what is wrong, a role of the team, and an agent.
func TestConfigSetRefuses(t *testing.T) {
	t.Parallel()
	dir, _, _ := teamRepo(t, "")
	mustBfc(t, dir, "config", "set", "grill.effort", "low")
	before := readFile(t, personalFile(dir))
	for want, args := range map[string][]string{
		"team setting":   {"set", "task.effort", "low"},
		"through a pull": {"unset", "review.effort"},
		"medium":         {"set", "grill.effort", "huge"},
		"no such role":   {"set", "boss.effort", "low"},
		"<role>.<key>":   {"set", "effort", "low"},
		"Write":          {"set", "firstmate.tools", "Write"},
	} {
		if out, err := bfcIn(t, dir, append([]string{"config"}, args...)...); err == nil || !strings.Contains(out, want) {
			t.Errorf("bfc config %q: %v, want an error with %q\n%s", args, err, want, out)
		}
	}
	// Each mark is enough: a session that bfc started may lose one of them.
	for _, mark := range []string{agentEnv, runEnv, claude.StartedEnv} {
		setEnv(t, mark, "1")
		for _, args := range [][]string{{"set", "firstmate.commands", "all"}, {"unset", "grill.effort"}} {
			if out, err := bfcIn(t, dir, append([]string{"config"}, args...)...); err == nil || !strings.Contains(out, "refuses to run inside an agent") {
				t.Errorf("bfc config %q with %s: %v\n%s", args, mark, err, out)
			}
		}
		setEnv(t, mark, "")
	}
	setEnv(t, agentEnv, "1")
	if out, err := bfcIn(t, dir, "config"); err != nil {
		t.Errorf("an agent may read the settings: %v\n%s", err, out)
	}
	if got := readFile(t, personalFile(dir)); got != before {
		t.Errorf("the personal file changed:\n%s", got)
	}
	if got := gitIn(t, dir, "status", "--porcelain"); got != "" {
		t.Errorf("git status: %s", got)
	}
}

// Plan bfc-p4jw AC-10: a server that .mcp.json does not have is a warning,
// not only for the settings in force but also for those of the checkout.
func TestDoctorWarnsAboutAMissingServer(t *testing.T) {
	t.Parallel()
	dir, _, _ := teamRepo(t, "roles:\n  task:\n    mcp: [docs, gone]\n")
	mustBfc(t, dir, "config", "set", "firstmate.mcp", "docs, lost")
	writeFile(t, filepath.Join(dir, ".beforecode", "config.yaml"), rolesConfig(t, "roles:\n  review:\n    mcp: [docs, later]\n"))
	out, _ := bfcIn(t, dir, "doctor")
	for _, want := range []string{"warn  roles:", `roles.task.mcp names "gone"`, `roles.firstmate.mcp names "lost"`, `roles.review.mcp names "later"`} {
		if !strings.Contains(out, want) {
			t.Errorf("bfc doctor lacks %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, `names "docs"`) {
		t.Errorf("bfc doctor warns about a server that is there:\n%s", out)
	}
	healthy, _, _ := teamRepo(t, "roles:\n  task:\n    mcp: [docs]\n")
	if out, _ := bfcIn(t, healthy, "doctor"); !strings.Contains(out, "ok    roles:") {
		t.Errorf("bfc doctor:\n%s", out)
	}
}
