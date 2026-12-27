package config_test

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/admSla99/BeforeCode/internal/config"
)

const rolesHead = "approval:\n  required_approvals: 1\nsync:\n  enabled: false\n"

// Plan bfc-p4jw AC-7: version 12 has the settings of the roles.
func TestTheRolesSection(t *testing.T) {
	t.Parallel()
	data := []byte("version: 12\n" + rolesHead + `roles:
  firstmate:
    effort: low
    skills: [release, review-notes]
    tools: [WebSearch]
    commands: [go test, "a, b"]
  grill:
    skills: off
  thread:
    tools: []
  task:
    mcp: [playwright]
  doctor:
`)
	want := map[string]config.Role{
		"firstmate": {Effort: "low", SkillNames: []string{"release", "review-notes"}, Tools: []string{"WebSearch"}, Commands: []string{"go test", "a, b"}},
		"grill":     {Skills: "off"},
		"thread":    {Tools: []string{}},
		"task":      {MCP: []string{"playwright"}},
		"doctor":    {},
	}
	c, err := config.Parse(data)
	if err != nil || !reflect.DeepEqual(c.Roles, want) {
		t.Fatalf("Parse = %+v, %v; want %+v", c.Roles, err, want)
	}
	if again, err := config.Parse(config.Render(c)); err != nil || !reflect.DeepEqual(again.Roles, want) {
		t.Errorf("round trip = %+v, %v; want %+v\n%s", again.Roles, err, want, config.Render(c))
	}
	all, err := config.Parse([]byte("version: 12\n" + rolesHead + "roles:\n  firstmate:\n    skills: all\n    commands: all\n"))
	if err != nil || !all.Roles["firstmate"].AllCommands || all.Roles["firstmate"].Skills != "all" {
		t.Errorf("all: %+v, %v", all.Roles, err)
	}
	if old, err := config.Parse([]byte("version: 11\n" + rolesHead)); err != nil || old.Roles != nil {
		t.Errorf("version 11 without the section: %+v, %v", old.Roles, err)
	}
}

// Plan bfc-p4jw AC-7, AC-12, AC-15: what is wrong names its key.
func TestTheRolesSectionRefusesWhatIsWrong(t *testing.T) {
	t.Parallel()
	for section, want := range map[string][]string{
		"  boss:\n    effort: low\n":                   {"roles.boss", "no such role", "firstmate"},
		"  task:\n    effort: huge\n":                  {"roles.task.effort", "medium", `"huge"`},
		"  task:\n    effort: [low]\n":                 {"roles.task.effort"},
		"  task:\n    skills: some\n":                  {"roles.task.skills", "project", `"some"`},
		"  task:\n    skills: [../x]\n":                {"roles.task.skills", "../x"},
		"  task:\n    model: opus\n":                   {"roles.task.model", "effort"},
		"  firstmate:\n    tools: [Edit]\n":            {"roles.firstmate.tools", "Edit"},
		"  review:\n    tools: [WebSearch, Write]\n":   {"roles.review.tools", "Write"},
		"  pull-request:\n    tools: [NotebookEdit]\n": {"roles.pull-request.tools", "NotebookEdit"},
		"  thread:\n    tools: [\"Bash(rm:*)\"]\n":     {"roles.thread.tools", "Bash(rm:*)"},
		"  task:\n    tools: [PowerShell]\n":           {"roles.task.tools", "PowerShell"},
		"  doctor:\n    tools: [Bash]\n":               {"roles.doctor.tools", "Bash"},
		"  thread:\n    tools: [Skill]\n":              {"roles.thread.tools", "skills", "all"},
		"  thread:\n    tools: WebSearch\n":            {"roles.thread.tools", "list"},
		"  task:\n    mcp: [1]\n":                      {"roles.task.mcp", "quote"},
		"  task:\n    commands: [go test]\n":           {"roles.task.commands", "firstmate"},
		"  firstmate:\n    commands: some\n":           {"roles.firstmate.commands", "all"},
		"  firstmate:\n    commands: [\"\"]\n":         {"roles.firstmate.commands", "empty"},
		"  task:\n    effort: low\n    effort: high\n": {"effort"},
		"  - task\n":    {"roles"},
		"  task: low\n": {"roles.task"},
	} {
		_, err := config.Parse([]byte("version: 12\n" + rolesHead + "roles:\n" + section))
		for _, w := range want {
			if err == nil || !strings.Contains(err.Error(), w) {
				t.Errorf("%q: %v, want an error with %q", section, err, w)
			}
		}
	}
	if _, err := config.Parse([]byte("version: 11\n" + rolesHead + "roles:\n  task:\n    effort: low\n")); err == nil || !strings.Contains(err.Error(), "roles") || !strings.Contains(err.Error(), "version 12") {
		t.Errorf("the section in version 11: %v", err)
	}
	for data, want := range map[string]string{
		"roles:\n  task:\n    effort: low\n":               "team setting",
		"version: 12\nroles:\n  grill:\n    effort: low\n": "only the section roles",
		"roles:\n  grill:\n    commands: all\n":            "firstmate",
	} {
		if _, err := config.ParsePersonal([]byte(data)); err == nil || !strings.Contains(err.Error(), want) || !strings.Contains(err.Error(), ".git/beforecode/config.yaml") {
			t.Errorf("personal %q: %v, want an error with %q and the file", data, err, want)
		}
	}
	// A role that edits may name the tools it has.
	if _, err := config.Parse([]byte("version: 12\n" + rolesHead + "roles:\n  task:\n    tools: [Edit, NotebookEdit]\n")); err != nil {
		t.Error(err)
	}
}

// Plan bfc-p4jw AC-17: set and unset change one key and keep the rest.
func TestSetAndUnsetAPersonalSetting(t *testing.T) {
	t.Parallel()
	data := []byte("# mine\nroles:\n  grill:\n    effort: max # hard questions\n")
	for _, c := range []struct{ role, key, value string }{
		{"firstmate", "skills", "off"},
		{"firstmate", "commands", "go test, go vet"},
		{"firstmate", "tools", "[]"},
		{"thread", "mcp", `[docs, "a, b"]`},
		{"thread", "effort", "low"},
		{"thread", "effort", "high"},
	} {
		var err error
		if data, err = config.SetPersonal(data, c.role, c.key, c.value); err != nil {
			t.Fatalf("set %v: %v", c, err)
		}
	}
	want := map[string]config.Role{
		"grill":     {Effort: "max"},
		"firstmate": {Skills: "off", Commands: []string{"go test", "go vet"}, Tools: []string{}},
		"thread":    {MCP: []string{"docs", "a, b"}, Effort: "high"},
	}
	if got, err := config.ParsePersonal(data); err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("the file = %+v, %v; want %+v\n%s", got, err, want, data)
	}
	for _, kept := range []string{"# mine", "# hard questions"} {
		if !strings.Contains(string(data), kept) {
			t.Errorf("the comment %q is gone:\n%s", kept, data)
		}
	}
	for _, c := range []struct{ role, key, value, want string }{
		{"task", "effort", "low", "team setting"},
		{"boss", "effort", "low", "no such role"},
		{"grill", "effort", "huge", "grill.effort"},
		{"grill", "nosuch", "x", "grill.nosuch"},
		{"grill", "tools", "Write", "grill.tools"},
		{"grill", "tools", "", "empty"},
		{"grill", "tools", "[a", "grill.tools"},
	} {
		if _, err := config.SetPersonal(data, c.role, c.key, c.value); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("set %v: %v, want an error with %q", c, err, c.want)
		}
	}
	if _, err := config.UnsetPersonal(data, "task", "effort"); err == nil || !strings.Contains(err.Error(), "team setting") {
		t.Errorf("unset of a team role: %v", err)
	}
	if _, err := config.UnsetPersonal(data, "grill", "nosuch"); err == nil {
		t.Error("unset of an unknown key passes")
	}
	// An invalid value goes away with unset, and the last key takes the file
	// with it.
	data = []byte("roles:\n  grill:\n    effort: huge\n    skills: off\n")
	if _, err := config.SetPersonal(data, "grill", "skills", "all"); err == nil || !strings.Contains(err.Error(), "by hand") {
		t.Errorf("set beside another problem: %v", err)
	}
	data, err := config.UnsetPersonal(data, "grill", "effort")
	if err != nil {
		t.Fatal(err)
	}
	if data, err = config.UnsetPersonal(data, "grill", "skills"); err != nil || len(data) != 0 {
		t.Errorf("the empty file = %q, %v", data, err)
	}
	if data, err = config.UnsetPersonal(nil, "grill", "skills"); err != nil || len(data) != 0 {
		t.Errorf("unset without a file = %q, %v", data, err)
	}
}

func TestTheRolesWithPersonalSettings(t *testing.T) {
	t.Parallel()
	var personal []string
	for _, r := range config.RoleNames() {
		if config.PersonalRole(r) {
			personal = append(personal, r)
		}
	}
	if want := []string{"firstmate", "grill", "write-plan", "thread", "crewmate"}; !slices.Equal(personal, want) {
		t.Errorf("personal roles = %q, want %q", personal, want)
	}
}

// Plan bfc-1716 AC-10: what one crewmate may cost is a positive amount with at
// most two decimals, in the personal file alone.
func TestTheCostLimitOfACrewmate(t *testing.T) {
	t.Parallel()
	for value, cents := range map[string]int64{"5": 500, "0.05": 5, "2.5": 250, "12.34": 1234, " 7.00 ": 700} {
		data, err := config.SetPersonal(nil, "crewmate", "max_cost", value)
		if err != nil {
			t.Errorf("%q: %v", value, err)
			continue
		}
		roles, err := config.ParsePersonal(data)
		if r := roles["crewmate"]; err != nil || r.MaxCost != cents || r.MaxCostUSD() != float64(cents)/100 || r.Value("max_cost") != float64(cents)/100 {
			t.Errorf("%q: %+v, %v; want %d cents\n%s", value, r, err, cents, data)
		}
		if data, err = config.UnsetPersonal(data, "crewmate", "max_cost"); err != nil || len(data) != 0 {
			t.Errorf("unset %q: %q, %v", value, data, err)
		}
	}
	for _, value := range []string{"0", "0.00", "-1", "1.234", "1e3", "5,50", "05", ".5", "5.", "abc", "", "$5", "[5]", "0x10", "Inf", "99999999"} {
		if _, err := config.SetPersonal(nil, "crewmate", "max_cost", value); err == nil || !strings.Contains(err.Error(), "crewmate.max_cost") {
			t.Errorf("set %q: %v, want an error that names the key", value, err)
		}
		if _, err := config.ParsePersonal([]byte("roles:\n  crewmate:\n    max_cost: '" + value + "'\n")); err == nil {
			t.Errorf("a file with %q is valid", value)
		}
	}
	if _, err := config.SetPersonal(nil, "firstmate", "max_cost", "5"); err == nil || !strings.Contains(err.Error(), "crewmate only") {
		t.Errorf("a limit of the First mate: %v", err)
	}
	if r := (config.Role{}); r.Has("max_cost") || r.Value("max_cost") != nil {
		t.Errorf("without a limit: %v", r.Value("max_cost"))
	}
}

// Plan bfc-1716 AC-9: the team may set the role of a crewmate for a question
// from version 13 on, but not what a developer spends; an older file without
// the role stays valid.
func TestTheRoleOfACrewmateNeedsVersion13(t *testing.T) {
	t.Parallel()
	section := rolesHead + "roles:\n  crewmate:\n    effort: high\n    tools: [WebSearch, Edit]\n"
	c, err := config.Parse([]byte("version: 13\n" + section))
	if err != nil || c.Roles["crewmate"].Effort != "high" {
		t.Fatalf("version 13: %+v, %v", c.Roles, err)
	}
	if again, err := config.Parse(config.Render(c)); err != nil || !reflect.DeepEqual(again.Roles, c.Roles) {
		t.Errorf("round trip = %+v, %v", again.Roles, err)
	}
	if _, err := config.Parse([]byte("version: 12\n" + section)); err == nil || !strings.Contains(err.Error(), "roles.crewmate needs version 13") {
		t.Errorf("version 12: %v", err)
	}
	if _, err := config.Parse([]byte("version: 12\n" + rolesHead + "roles:\n  task:\n    effort: high\n")); err != nil {
		t.Errorf("version 12 without the role: %v", err)
	}
	if _, err := config.Parse([]byte("version: 13\n" + rolesHead + "roles:\n  crewmate:\n    max_cost: 5\n")); err == nil || !strings.Contains(err.Error(), "personal setting") || !strings.Contains(err.Error(), "bfc config set crewmate.max_cost") {
		t.Errorf("a limit of the team: %v", err)
	}
}

// Plan bfc-8dfc AC-12: auto resume is on or off, off without the key, and only
// a developer's own setting.
func TestAutoResumeIsPersonal(t *testing.T) {
	t.Parallel()
	for _, value := range []string{"on", "off"} {
		data, err := config.SetPersonal(nil, "crewmate", "auto_resume", value)
		if err != nil {
			t.Fatal(err)
		}
		roles, err := config.ParsePersonal(data)
		if r := roles["crewmate"]; err != nil || r.AutoResume != value || !r.Has("auto_resume") || r.Value("auto_resume") != value {
			t.Errorf("set %s: %+v, %v", value, roles, err)
		}
		if data, err = config.UnsetPersonal(data, "crewmate", "auto_resume"); err != nil || len(data) != 0 {
			t.Errorf("unset %s: %q, %v", value, data, err)
		}
	}
	for _, value := range []string{"", "yes", "true", "1", "[on]"} {
		if _, err := config.SetPersonal(nil, "crewmate", "auto_resume", value); err == nil || !strings.Contains(err.Error(), "must be on or off") {
			t.Errorf("set %q: %v", value, err)
		}
	}
	if _, err := config.SetPersonal(nil, "task", "auto_resume", "on"); err == nil {
		t.Error("a Task has it")
	}
	if _, err := config.SetPersonal(nil, "firstmate", "auto_resume", "on"); err == nil || !strings.Contains(err.Error(), "crewmate only") {
		t.Errorf("the First mate has it: %v", err)
	}
	if r := (config.Role{}); r.Has("auto_resume") || r.Value("auto_resume") != "off" {
		t.Errorf("without the key: %v", r.Value("auto_resume"))
	}
	if _, err := config.Parse([]byte("version: 13\n" + rolesHead + "roles:\n  crewmate:\n    auto_resume: on\n")); err == nil || !strings.Contains(err.Error(), "personal setting") || !strings.Contains(err.Error(), "bfc config set crewmate.auto_resume") {
		t.Errorf("a team file: %v", err)
	}
}
