package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/admSla99/BeforeCode/internal/agent"
	"github.com/admSla99/BeforeCode/internal/config"
	"github.com/admSla99/BeforeCode/internal/doctor"
	"github.com/admSla99/BeforeCode/internal/store"
)

// This file has what a session of each role starts with beside its own preset
// (ADR 0051): the tools it is offered, how hard it thinks, its skills and its
// MCP servers. The presets, one function beside the owner of each role, say
// what the session may do with them. Three layers decide, and the last one
// that has a key wins: the table here, the team's section roles on the default
// branch, and for the roles that work for one developer their own file in the
// clone.

// roleDefaults are the settings of a role that no config has to name.
type roleDefaults struct {
	// tools are the built-in tools that Claude Code offers. The config adds
	// to them.
	tools []string
	// effort is how hard the model thinks.
	effort string
	// skills are the skills it is told of.
	skills string
	// rtk is how it may run its commands behind rtk.
	rtk rtkForm
}

// rtkForm is how the session of a role gets the output of the commands that a
// hook of the developer may put behind rtk (ADR 0059).
type rtkForm int

const (
	// rtkNone is for a session whose commands rtk does not rewrite.
	rtkNone rtkForm = iota
	// rtkShort permits each command behind rtk, which shortens its output.
	rtkShort
	// rtkWhole is rtkShort, but what shows a change is permitted only in the
	// form that rtk leaves alone: the session judges the change.
	rtkWhole
)

var (
	offeredToRead = []string{"Bash", "Read", "Grep", "Glob"}
	offeredToEdit = []string{"Bash", "Read", "Edit", "Write", "Grep", "Glob"}
)

// The efforts of the table.
const (
	effortLow    = "low"
	effortMedium = "medium"
	effortHigh   = "high"
)

// roleTable has the defaults of every role. Planning and the independent
// review think more, because a mistake there costs most later. The review and
// the plan check get no skills, so that they judge by the plan alone.
var roleTable = map[string]roleDefaults{
	roleTask:        {offeredToEdit, effortMedium, config.SkillsProject, rtkShort},
	roleCrewmate:    {offeredToEdit, effortMedium, config.SkillsProject, rtkShort},
	roleReviewFix:   {offeredToEdit, effortMedium, config.SkillsProject, rtkShort},
	roleReview:      {offeredToRead, effortHigh, config.SkillsOff, rtkWhole},
	roleGrill:       {offeredToRead, effortHigh, config.SkillsProject, rtkNone},
	roleWritePlan:   {offeredToRead, effortHigh, config.SkillsProject, rtkNone},
	roleFirstmate:   {offeredToRead, effortMedium, config.SkillsProject, rtkShort},
	roleThread:      {offeredToRead, effortMedium, config.SkillsProject, rtkNone},
	rolePlanCheck:   {offeredToRead, effortMedium, config.SkillsOff, rtkWhole},
	rolePullRequest: {[]string{"Bash"}, effortLow, config.SkillsOff, rtkShort},
	roleDoctor:      {nil, effortLow, config.SkillsOff, rtkNone},
}

// layer is where a setting comes from.
type layer string

const (
	layerBuiltIn  layer = "built in"
	layerTeam     layer = "team"
	layerPersonal layer = "personal"
)

// roleSettings are the settings of one role with every layer applied.
type roleSettings struct {
	config.Role
	// offered are the built-in tools of the table; Role.Tools add to them.
	offered []string
	// rtk is that of the table.
	rtk rtkForm
	// from is the layer of each key.
	from map[string]layer
	// servers are the MCP servers of .mcp.json, by name. It is read only for
	// a role that names one.
	servers map[string]json.RawMessage
}

// settingsOf returns the settings of role: the table, then the team's, then
// for a role that has them the developer's own.
func settingsOf(role string, team, personal map[string]config.Role) (roleSettings, error) {
	d, ok := roleTable[role]
	if !ok {
		return roleSettings{}, fmt.Errorf("bfc has no settings for the role %q", role)
	}
	r := roleSettings{Role: config.Role{Effort: d.effort, Skills: d.skills}, offered: d.tools, rtk: d.rtk, from: map[string]layer{}}
	for _, key := range append(slices.Clone(config.RoleKeys), config.CrewmateKeys...) {
		r.from[key] = layerBuiltIn
		if t := team[role]; t.Has(key) {
			r.Take(key, t)
			r.from[key] = layerTeam
		}
		if p := personal[role]; p.Has(key) && config.PersonalRole(role) {
			r.Take(key, p)
			r.from[key] = layerPersonal
		}
	}
	return r, nil
}

// mcpFile is the file with the MCP servers of a repository.
const mcpFile = ".mcp.json"

// teamRoles reads the team's section roles, which counts once it is on the
// default branch: a branch that somebody checks out must not give their First
// mate more.
func teamRoles(ctx context.Context, s *store.Store) (map[string]config.Role, error) {
	cfg, err := repoGit{ctx, s.Root(), s.Environ()}.config()
	return cfg.Roles, err
}

// personalConfig is the path of the developer's own settings in the clone of
// s. Its worktrees share it.
func personalConfig(ctx context.Context, s *store.Store) (string, error) {
	common, err := s.CommonDir(ctx)
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.FromSlash(common), filepath.FromSlash(config.PersonalPath)), nil
}

// personalRoles reads the developer's own settings, nil without the file.
func personalRoles(ctx context.Context, s *store.Store) (map[string]config.Role, error) {
	path, err := personalConfig(ctx, s)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return config.ParsePersonal(data)
}

// loadRole returns the settings of a role as they are now. A role that only
// the team sets never reads the developer's file, so a mistake in it stops no
// Task.
func loadRole(ctx context.Context, s *store.Store, role string) (roleSettings, error) {
	team, err := teamRoles(ctx, s)
	if err != nil {
		return roleSettings{}, err
	}
	var personal map[string]config.Role
	if config.PersonalRole(role) {
		if personal, err = personalRoles(ctx, s); err != nil {
			return roleSettings{}, err
		}
	}
	r, err := settingsOf(role, team, personal)
	if err == nil && len(r.MCP) > 0 {
		// A .mcp.json that cannot be read leaves the session without its
		// servers; bfc doctor says so.
		r.servers, _ = mcpServers(repoGit{ctx, s.Root(), s.Environ()}.onDefaultBranch(mcpFile))
	}
	return r, err
}

// mcpServers returns the servers of the content of a .mcp.json.
func mcpServers(data string) (map[string]json.RawMessage, error) {
	if data == "" {
		return nil, nil
	}
	var f struct {
		Servers map[string]json.RawMessage `json:"mcpServers"`
	}
	if err := json.Unmarshal([]byte(data), &f); err != nil {
		return nil, fmt.Errorf("%s: %w", mcpFile, err)
	}
	return f.Servers, nil
}

// notInToolName matches what Claude Code replaces in the name of a server
// when it names its tools.
var notInToolName = regexp.MustCompile(`[^A-Za-z0-9_-]`)

// bashPrefix allows the commands that start with prefix.
func bashPrefix(prefix string) string { return "Bash(" + prefix + ":*)" }

// wholeOutput tells a session that judges a diff how to read all of it.
const wholeOutput = "Write `RTK_DISABLED=1` before every `git diff`, `git log` and `git show`, as in `RTK_DISABLED=1 git show HEAD`: " +
	"without it a hook of the developer may cut the output, and then the command is refused. Run a refused one again with it."

// showsChange are the commands of git that rtkWhole keeps from rtk.
var showsChange = []string{"git diff", "git log", "git show", "git range-diff"}

// withRtk adds to tools what allows each of their commands behind rtk (ADR
// 0059): a hook of the developer may put it there, and Claude Code matches the
// command that this leaves. rtk read is what it makes of cat, head and tail. With
// rtkWhole a command that shows a change gets the prefix that keeps rtk away.
func withRtk(form rtkForm, tools []string) []string {
	if form == rtkNone {
		return tools
	}
	all := slices.Clone(tools)
	add := func(command string) {
		if tool := bashPrefix(command); !slices.Contains(all, tool) {
			all = append(all, tool)
		}
	}
	for _, tool := range tools {
		rest, isBash := strings.CutPrefix(tool, "Bash(")
		command, isPrefix := strings.CutSuffix(rest, ":*)")
		if !isBash || !isPrefix || strings.HasPrefix(command, "rtk ") {
			continue
		}
		if form == rtkWhole && slices.Contains(showsChange, command) {
			add("RTK_DISABLED=1 " + command)
			continue
		}
		add("rtk " + command)
		if slices.Contains([]string{"cat", "head", "tail"}, command) {
			add("rtk read")
		}
	}
	return all
}

// equip gives t the settings of its role. What the config adds is allowed too,
// because a headless session cannot ask. An effort that the preset names
// itself stays, as that of a wake of the First mate.
func (r roleSettings) equip(t agent.Task) agent.Task {
	t.Tools, t.AllowedTools = slices.Clone(r.offered), withRtk(r.rtk, slices.Clone(t.AllowedTools))
	for _, tool := range r.Tools {
		if !slices.Contains(t.Tools, tool) {
			t.Tools = append(t.Tools, tool)
			t.AllowedTools = append(t.AllowedTools, tool)
		}
	}
	if r.AllCommands {
		t.AllowedTools = append(t.AllowedTools, "Bash")
	}
	for _, prefix := range r.Commands {
		t.AllowedTools = append(t.AllowedTools, bashPrefix(prefix))
	}
	if len(r.Commands) > 0 {
		t.AllowedTools = withRtk(r.rtk, t.AllowedTools)
	}
	switch {
	case r.Skills == config.SkillsAll: // Claude Code's own tool, with the developer's and all plugins' skills
		t.Tools = append(t.Tools, "Skill")
		t.AllowedTools = append(t.AllowedTools, "Skill")
	case r.Skills != config.SkillsOff && t.Dir != "":
		skills, _ := roleSkills(t.Dir)
		t.Prompt += skillList(r.skillsFor(skills))
	}
	if len(t.Tools) == 0 {
		t.Tools = agent.NoTools
	}
	if t.Effort == "" {
		t.Effort = r.Effort
	}
	servers := map[string]json.RawMessage{}
	for _, name := range r.MCP {
		if server, ok := r.servers[name]; ok && servers[name] == nil {
			servers[name] = server
			t.AllowedTools = append(t.AllowedTools, "mcp__"+notInToolName.ReplaceAllString(name, "_"))
		}
	}
	if len(servers) > 0 {
		if data, err := json.Marshal(map[string]any{"mcpServers": servers}); err == nil {
			t.MCPConfig = string(data)
		}
	}
	return t
}

// sessions starts the Claude Code sessions of a clone: each with the settings
// of its role as they are at that moment, and each with a line in the usage
// log. Without a store they have the settings of the table.
type sessions struct {
	s   *store.Store
	log usageLog
}

func sessionsOf(ctx context.Context, s *store.Store) sessions {
	return sessions{s, usageLogOf(ctx, s)}
}

// start starts one session of w.role on a.
func (x sessions) start(ctx context.Context, a agent.Agent, w work, t agent.Task) (<-chan agent.Event, error) {
	settings, err := x.role(ctx, w.role)
	if err != nil {
		return nil, err
	}
	return x.log.start(ctx, a, w, settings.equip(t))
}

func (x sessions) role(ctx context.Context, role string) (roleSettings, error) {
	if x.s == nil {
		return settingsOf(role, nil, nil)
	}
	return loadRole(ctx, x.s, role)
}

// roleProblems says what the settings of the file name that is not there.
func roleProblems(file string, all map[string]config.Role, servers map[string]json.RawMessage, skills []roleSkill) []string {
	var out []string
	for _, role := range config.RoleNames() {
		for _, name := range all[role].MCP {
			if _, ok := servers[name]; !ok {
				out = append(out, fmt.Sprintf("%s: roles.%s.%s names %q, which %s does not have; the session starts without it", file, role, config.KeyMCP, name, mcpFile))
			}
		}
		for _, name := range all[role].SkillNames {
			if !slices.ContainsFunc(skills, func(s roleSkill) bool { return s.name == name }) {
				out = append(out, fmt.Sprintf("%s: roles.%s.%s names %q, and no file in %s has such a skill for an agent; the session starts without it", file, role, config.KeySkills, name, strings.Join(skillDirs, " or ")))
			}
		}
	}
	return out
}

// checkRoles is what bfc doctor asks about the settings of the roles: the
// skills that each role gets in this checkout, and what the team's section of
// the default branch and of this checkout, and the developer's own file name
// that is not there.
func checkRoles(ctx context.Context, s *store.Store) (found doctor.Roles, err error) {
	git := repoGit{ctx, s.Root(), s.Environ()}
	team, err := teamRoles(ctx, s)
	if err != nil {
		return found, err
	}
	personal, err := personalRoles(ctx, s)
	if err != nil {
		return found, err
	}
	skills, broken := roleSkills(s.Root())
	found.Problems = broken
	for _, name := range config.RoleNames() {
		r, err := settingsOf(name, team, personal)
		if err != nil {
			return found, err
		}
		var names []string
		for _, skill := range r.skillsFor(skills) {
			names = append(names, skill.name)
		}
		switch {
		case r.Skills == config.SkillsAll:
			found.Skills = append(found.Skills, name+": every skill of Claude Code")
		case len(names) > 0:
			found.Skills = append(found.Skills, name+": "+strings.Join(names, ", "))
		}
	}
	add := func(problems []string) {
		for _, p := range problems {
			if !slices.Contains(found.Problems, p) {
				found.Problems = append(found.Problems, p)
			}
		}
	}
	servers, err := mcpServers(git.onDefaultBranch(mcpFile))
	if err != nil {
		add([]string{"the default branch's " + err.Error()})
	}
	add(roleProblems(config.Path, team, servers, skills))
	add(roleProblems(".git/"+config.PersonalPath, personal, servers, skills))
	// The checkout has what a pull request would bring; its config is valid,
	// or the config check has said so.
	if cfg, found, err := readConfig(s); err == nil && found {
		data, _ := os.ReadFile(filepath.Join(s.Root(), mcpFile))
		here, err := mcpServers(strings.TrimSpace(string(data)))
		if err != nil {
			add([]string{err.Error()})
		}
		add(roleProblems(config.Path, cfg.Roles, here, skills))
	}
	return found, nil
}
