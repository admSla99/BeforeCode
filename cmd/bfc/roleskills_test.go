package main

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/admSla99/BeforeCode/internal/agent"
	"github.com/admSla99/BeforeCode/internal/config"
	"github.com/admSla99/BeforeCode/internal/tui"
)

func writeSkill(t *testing.T, dir, path, text string) {
	t.Helper()
	writeFile(t, filepath.Join(dir, filepath.FromSlash(path), "SKILL.md"), text)
}

// skilledRepo is teamRepo with skills of every kind in both directories.
func skilledRepo(t *testing.T, roles string) (dir, short, args string) {
	t.Helper()
	dir, short, args = teamRepo(t, roles)
	writeSkill(t, dir, ".claude/skills/beforecode", "---\nname: beforecode\ndescription: Plans live in bfc.\n---\n")
	writeSkill(t, dir, ".claude/skills/release", "---\nname: release\ndescription: >\n  Release a version,\n  with its notes.\n---\n\nTag it.\n")
	writeSkill(t, dir, ".agents/skills/triage", "---\r\nname: triage\r\ndescription: Sort a new issue: label it, then answer.\r\n---\r\n\r\nRead it.\r\n")
	writeSkill(t, dir, ".agents/skills/release", "---\nname: release\ndescription: The second copy.\n---\n")
	writeSkill(t, dir, ".agents/skills/by-hand", "---\nname: by-hand\ndescription: Only for people.\ndisable-model-invocation: true\n---\n")
	writeSkill(t, dir, ".agents/skills/broken", "# No front matter\n")
	return dir, short, args
}

const (
	releaseLine = "- release: Release a version, with its notes. (`.claude/skills/release/SKILL.md`)"
	triageLine  = "- triage: Sort a new issue: label it, then answer. (`.agents/skills/triage/SKILL.md`)"
	skillsHead  = "## Skills of this repository"
)

// promptOf is the prompt of the last start of the fake Claude Code.
func promptOf(t *testing.T, args string) string {
	t.Helper()
	_, prompt, _ := strings.Cut(readFile(t, args), "\n--\n")
	return strings.TrimSpace(prompt)
}

// Plan bfc-p4jw AC-8: every turn ends with the skills of the repository, also
// one that a later turn of the kept session finds for the first time.
func TestThePromptListsTheSkillsOfTheRepository(t *testing.T) {
	t.Parallel()
	dir, short, args := skilledRepo(t, "")
	got := tell(t, dir, args)
	if p := promptOf(t, args); !strings.HasSuffix(p, "read its file and follow it:\n\n"+releaseLine+"\n"+triageLine) || strings.Contains(p, "- beforecode:") || strings.Contains(p, "by-hand") {
		t.Errorf("the prompt does not end with the skills:\n%s", p)
	}
	if slices.Contains(got["--tools"], "Skill") {
		t.Errorf("tools %q: the Skill tool brings every skill of the developer", got["--tools"])
	}
	writeSkill(t, dir, ".agents/skills/zebra", "---\nname: zebra\ndescription: Paint stripes.\n---\n")
	if got := tell(t, dir, args); got["--resume"] == nil || !strings.HasSuffix(promptOf(t, args), triageLine+"\n- zebra: Paint stripes. (`.agents/skills/zebra/SKILL.md`)") {
		t.Errorf("the next turn of the session does not know the new skill:\n%s", promptOf(t, args))
	}
	if _, err := runTurn(t, grillIn(t, dir), short, tui.GrillTurn{Kind: tui.TurnAsk}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(promptOf(t, args), releaseLine) {
		t.Errorf("the Grill does not know the skills:\n%s", promptOf(t, args))
	}
}

// Plan bfc-p4jw AC-8, AC-9: the value of skills decides what a session of any
// role is told of, in the directory that it works in.
func TestTheSkillsSetting(t *testing.T) {
	t.Parallel()
	dir, _, _ := skilledRepo(t, "")
	for name, c := range map[string]struct {
		set    config.Role
		lines  []string
		offers bool
	}{
		"off":          {set: config.Role{Skills: "off"}},
		"project":      {set: config.Role{Skills: "project"}, lines: []string{releaseLine, triageLine}},
		"a list":       {set: config.Role{SkillNames: []string{"triage", "gone", "beforecode", "by-hand"}}, lines: []string{triageLine}},
		"an empty one": {set: config.Role{SkillNames: []string{}}},
		"all":          {set: config.Role{Skills: "all"}, offers: true},
	} {
		for role := range roleTable {
			r, err := settingsOf(role, map[string]config.Role{role: c.set}, nil)
			if err != nil {
				t.Fatal(err)
			}
			got := r.equip(agent.Task{Prompt: "Go.", Dir: dir})
			want := "Go."
			if len(c.lines) > 0 {
				want += "\n\n" + skillsHead + "\n\nBefore you do what one of these skills is for, read its file and follow it:\n\n" + strings.Join(c.lines, "\n")
			}
			if got.Prompt != want {
				t.Errorf("%s, %s: prompt %q, want %q", role, name, got.Prompt, want)
			}
			if slices.Contains(got.Tools, "Skill") != c.offers || slices.Contains(got.AllowedTools, "Skill") != c.offers {
				t.Errorf("%s, %s: tools %q, allowed %q", role, name, got.Tools, got.AllowedTools)
			}
			if empty := r.equip(agent.Task{Prompt: "Go.", Dir: t.TempDir()}); empty.Prompt != "Go." {
				t.Errorf("%s, %s: a repository without skills changes the prompt: %q", role, name, empty.Prompt)
			}
		}
	}
	for role, d := range roleTable {
		judges := role == roleReview || role == rolePlanCheck || role == rolePullRequest || role == roleDoctor
		if (d.skills == config.SkillsOff) != judges || !judges && d.skills != config.SkillsProject {
			t.Errorf("the skills of %s are %s", role, d.skills)
		}
	}
}

// Plan bfc-p4jw AC-10.
func TestDoctorNamesTheSkillsAndWhatIsWrong(t *testing.T) {
	t.Parallel()
	dir, _, _ := skilledRepo(t, "roles:\n  task:\n    skills: [triage, gone]\n  thread:\n    skills: all\n")
	writeSkill(t, dir, ".agents/skills/mute", "---\nname: mute\n---\n")
	mustBfc(t, dir, "config", "set", "grill.skills", "by-hand")
	out, _ := bfcIn(t, dir, "doctor")
	for _, want := range []string{
		"warn  roles:",
		"firstmate: release, triage\n", "task: triage\n", "thread: every skill of Claude Code\n",
		`roles.task.skills names "gone"`, `roles.grill.skills names "by-hand"`,
		".agents/skills/broken/SKILL.md has no front matter", ".agents/skills/mute/SKILL.md has no description",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("bfc doctor lacks %q:\n%s", want, out)
		}
	}
	for _, not := range []string{"review: ", "plan-check: ", "grill: ", `names "triage"`} {
		if strings.Contains(out, not) {
			t.Errorf("bfc doctor has %q:\n%s", not, out)
		}
	}
}

func TestReadSkillHead(t *testing.T) {
	t.Parallel()
	for text, want := range map[string]string{
		"---\nname: a\ndescription: Does it.\n---\n":                "Does it.",
		"\ufeff---\nname: a\ndescription: 'Quoted: yes'\n---\nBody": "Quoted: yes",
		"---\nname: a\ndescription: One: two\nother: [x\n---\n":     "One: two",
		"---\nname: a\ndescription: Does it.\n":                     "error: no front matter",
		"---\ndescription: Does it.\n---\n":                         "error: no name",
		"---\nname: a\ndescription: ''\n---\n":                      "error: no description",
		"":                                                          "error: no front matter",
	} {
		h, err := readSkillHead(text)
		if why, ok := strings.CutPrefix(want, "error: "); ok {
			if err == nil || !strings.Contains(err.Error(), why) {
				t.Errorf("%q: %+v, %v; want %q", text, h, err, want)
			}
			continue
		}
		if err != nil || h.Description != want {
			t.Errorf("%q: %+v, %v; want %q", text, h, err, want)
		}
	}
	long, err := readSkillHead("---\nname: a\ndescription: " + strings.Repeat("word ", 1000) + "\n---\n")
	if err != nil || len([]rune(long.Description)) > maxSkillDescription+1 {
		t.Errorf("a long description has %d characters, %v", len(long.Description), err)
	}
}
