package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"
)

// This file is the section roles (version 12, ADR 0051): the settings of the
// Claude Code sessions that bfc starts, per role. The team's section stands in
// Path, and a developer's own in PersonalPath.

// PersonalPath is where a developer's own settings live, relative to the git
// directory that the worktrees of a clone share. It is never committed.
const PersonalPath = "beforecode/config.yaml"

// personalName is PersonalPath as an error names it.
const personalName = ".git/" + PersonalPath

type roleInfo struct {
	name string
	// personal: the role works for one developer, whose own setting wins.
	personal bool
	// edits: the role may write files.
	edits bool
}

// roles are the names of the roles in the order bfc shows them, and what the
// section may say of each.
var roles = []roleInfo{
	{name: "firstmate", personal: true},
	{name: "grill", personal: true},
	{name: "write-plan", personal: true},
	{name: "thread", personal: true},
	{name: CrewmateRole, personal: true, edits: true},
	{name: "task", edits: true},
	{name: "review-fix", edits: true},
	{name: "review"},
	{name: "plan-check"},
	{name: "pull-request"},
	{name: "doctor"},
}

// RoleNames returns the names of the roles, those with personal settings
// first.
func RoleNames() []string {
	names := make([]string, 0, len(roles))
	for _, r := range roles {
		names = append(names, r.name)
	}
	return names
}

// PersonalRole reports whether a developer may have their own settings of
// the role. Every other role makes what the team relies on.
func PersonalRole(name string) bool {
	return slices.ContainsFunc(roles, func(r roleInfo) bool { return r.name == name && r.personal })
}

// The keys of a role.
const (
	KeyEffort   = "effort"
	KeySkills   = "skills"
	KeyTools    = "tools"
	KeyMCP      = "mcp"
	KeyCommands = "commands"
	KeyMaxCost  = "max_cost"
	// KeyAutoResume says whether work that waited at the limit of the
	// subscription goes on by itself.
	KeyAutoResume = "auto_resume"
)

// The values of KeyAutoResume. Without the key it is Off.
const (
	On  = "on"
	Off = "off"
)

// CrewmateKeys are the keys of the role CrewmateRole only.
var CrewmateKeys = []string{KeyMaxCost, KeyAutoResume}

// RoleKeys are the keys of a role that every file may have, in the order bfc
// shows them. KeyCommands is one of the First mate only.
var RoleKeys = []string{KeyEffort, KeySkills, KeyTools, KeyMCP, KeyCommands}

// CommandsRole is the one role with KeyCommands.
const CommandsRole = "firstmate"

// CrewmateRole is the one role with CrewmateKeys, which only a personal file
// has: they spend what one developer pays for, and the team relies on neither.
const CrewmateRole = "crewmate"

// KeysOf returns the keys of the role name.
func KeysOf(name string) []string {
	keys := slices.DeleteFunc(slices.Clone(RoleKeys), func(key string) bool { return key == KeyCommands && name != CommandsRole })
	if name == CrewmateRole {
		keys = append(keys, CrewmateKeys...)
	}
	return keys
}

// Efforts are the values of effort, as Claude Code names them.
var Efforts = []string{"low", "medium", "high", "xhigh", "max"}

// The values of skills beside a list of names.
const (
	SkillsOff     = "off"
	SkillsProject = "project"
	SkillsAll     = "all"
)

// CommandsAll is the value of commands beside a list of prefixes.
const CommandsAll = "all"

// Role is what one file says of a role. A key that it does not have is the
// zero value; a list that it has is never nil, because an empty one takes away
// what an earlier layer added.
type Role struct {
	Effort string
	// Skills is SkillsOff, SkillsProject or SkillsAll, or "" when SkillNames
	// lists them or the file has no key.
	Skills     string
	SkillNames []string
	Tools      []string
	MCP        []string
	// AllCommands is commands: all.
	AllCommands bool
	Commands    []string
	// MaxCost is max_cost, what one crewmate may cost, in cents. 0 is no limit.
	MaxCost int64
	// AutoResume is On or Off, "" without the key.
	AutoResume string
}

// MaxCostUSD is MaxCost in dollars.
func (r Role) MaxCostUSD() float64 { return float64(r.MaxCost) / 100 }

// Has reports whether the file has the key.
func (r Role) Has(key string) bool {
	switch key {
	case KeyEffort:
		return r.Effort != ""
	case KeySkills:
		return r.Skills != "" || r.SkillNames != nil
	case KeyTools:
		return r.Tools != nil
	case KeyMCP:
		return r.MCP != nil
	case KeyCommands:
		return r.AllCommands || r.Commands != nil
	case KeyMaxCost:
		return r.MaxCost != 0
	case KeyAutoResume:
		return r.AutoResume != ""
	}
	return false
}

// Take takes the key of from over, whole.
func (r *Role) Take(key string, from Role) {
	switch key {
	case KeyEffort:
		r.Effort = from.Effort
	case KeySkills:
		r.Skills, r.SkillNames = from.Skills, from.SkillNames
	case KeyTools:
		r.Tools = from.Tools
	case KeyMCP:
		r.MCP = from.MCP
	case KeyCommands:
		r.AllCommands, r.Commands = from.AllCommands, from.Commands
	case KeyMaxCost:
		r.MaxCost = from.MaxCost
	case KeyAutoResume:
		r.AutoResume = from.AutoResume
	}
}

// Value returns the value of the key as the file writes it: a word, or a
// list, which is never nil. That of KeyMaxCost is a number, nil without one.
func (r Role) Value(key string) any {
	list := func(l []string) any { return append([]string{}, l...) }
	switch {
	case key == KeyEffort:
		return r.Effort
	case key == KeySkills && r.Skills != "":
		return r.Skills
	case key == KeySkills:
		return list(r.SkillNames)
	case key == KeyTools:
		return list(r.Tools)
	case key == KeyMCP:
		return list(r.MCP)
	case key == KeyMaxCost && r.MaxCost == 0:
		return nil
	case key == KeyMaxCost:
		return r.MaxCostUSD()
	case key == KeyAutoResume && r.AutoResume == "":
		return Off
	case key == KeyAutoResume:
		return r.AutoResume
	case r.AllCommands:
		return CommandsAll
	}
	return list(r.Commands)
}

// ParsePersonal reads and validates a personal file: the section roles and
// nothing else.
func ParsePersonal(data []byte) (map[string]Role, error) {
	var f struct {
		Roles yaml.Node `yaml:"roles"`
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&f); err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("%s: %w (it has only the section roles)", personalName, err)
	}
	return parseRoles(f.Roles, personalName, true)
}

// parseRoles validates the section roles of the file.
func parseRoles(n yaml.Node, file string, personal bool) (map[string]Role, error) {
	if n.Kind == 0 || n.ShortTag() == "!!null" {
		return nil, nil
	}
	if n.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("%s: roles must name roles, such as %s, each with its keys", file, CommandsRole)
	}
	out := map[string]Role{}
	for i := 0; i+1 < len(n.Content); i += 2 {
		name, body := n.Content[i].Value, n.Content[i+1]
		if err := checkRole(name, personal); err != nil {
			return nil, fmt.Errorf("%s: roles.%s: %w", file, name, err)
		}
		if _, ok := out[name]; ok {
			return nil, fmt.Errorf("%s: roles.%s stands there twice", file, name)
		}
		var r Role
		if body.ShortTag() != "!!null" {
			if body.Kind != yaml.MappingNode {
				return nil, fmt.Errorf("%s: roles.%s must have keys: %s", file, name, strings.Join(KeysOf(name), ", "))
			}
			for j := 0; j+1 < len(body.Content); j += 2 {
				key := body.Content[j].Value
				if slices.Contains(CrewmateKeys, key) && name == CrewmateRole && !personal {
					return nil, fmt.Errorf("%s: roles.%s.%s is a personal setting, because it spends what one developer pays for; bfc config set %s.%s sets it in your clone", file, name, key, name, key)
				}
				if r.Has(key) {
					return nil, fmt.Errorf("%s: roles.%s.%s stands there twice", file, name, key)
				}
				if err := r.set(name, key, body.Content[j+1]); err != nil {
					return nil, fmt.Errorf("%s: roles.%s.%s %w", file, name, key, err)
				}
			}
		}
		out[name] = r
	}
	return out, nil
}

// checkRole refuses a name that is no role, and in a personal file one that
// only the team sets.
func checkRole(name string, personal bool) error {
	switch {
	case !slices.Contains(RoleNames(), name):
		return fmt.Errorf("no such role; the roles are %s", strings.Join(RoleNames(), ", "))
	case personal && !PersonalRole(name):
		return fmt.Errorf("this is a team setting, because the team relies on what the role makes; change it in %s through a pull request", Path)
	}
	return nil
}

// set reads the value of one key of the role name.
func (r *Role) set(name, key string, v *yaml.Node) error {
	var err error
	switch key {
	case KeyEffort:
		if v.Kind != yaml.ScalarNode || !slices.Contains(Efforts, v.Value) {
			return fmt.Errorf("must be one of %s, not %q", strings.Join(Efforts, ", "), v.Value)
		}
		r.Effort = v.Value
	case KeySkills:
		if v.Kind == yaml.ScalarNode {
			if !slices.Contains([]string{SkillsOff, SkillsProject, SkillsAll}, v.Value) {
				return fmt.Errorf("must be off, project, all or a list of names, not %q", v.Value)
			}
			r.Skills = v.Value
			return nil
		}
		r.SkillNames, err = names(v, "skill names", nameForm)
	case KeyTools:
		if r.Tools, err = names(v, "tool names", toolForm); err != nil {
			return err
		}
		for _, t := range r.Tools {
			if err := checkTool(name, t); err != nil {
				return err
			}
		}
	case KeyMCP:
		r.MCP, err = names(v, "servers of .mcp.json", nil)
	case KeyCommands:
		if name != CommandsRole {
			return fmt.Errorf("is a key of %s only", CommandsRole)
		}
		if v.Kind == yaml.ScalarNode {
			if v.Value != CommandsAll {
				return fmt.Errorf("must be all or a list of command prefixes, not %q", v.Value)
			}
			r.AllCommands = true
			return nil
		}
		r.Commands, err = names(v, "command prefixes", nil)
	case KeyAutoResume:
		if name != CrewmateRole {
			return fmt.Errorf("is a key of %s only", CrewmateRole)
		}
		if v.Kind != yaml.ScalarNode || v.Value != On && v.Value != Off {
			return fmt.Errorf("must be on or off, not %q", v.Value)
		}
		r.AutoResume = v.Value
	case KeyMaxCost:
		if name != CrewmateRole {
			return fmt.Errorf("is a key of %s only", CrewmateRole)
		}
		if r.MaxCost, err = cents(v); err != nil {
			return err
		}
	default:
		return fmt.Errorf("is no key of a role; the keys are %s", strings.Join(KeysOf(name), ", "))
	}
	return err
}

var (
	nameForm = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)
	toolForm = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9]*$`)
)

// ParseDollars reads an amount of dollars, such as 5 or 2.50, as cents.
func ParseDollars(s string) (int64, error) {
	if dollarsForm.MatchString(s) {
		if d, err := strconv.ParseFloat(s, 64); err == nil && d > 0 {
			return int64(math.Round(d * 100)), nil
		}
	}
	return 0, fmt.Errorf("must be a positive number of dollars with at most two decimals, such as 5 or 2.50, not %q", s)
}

var dollarsForm = regexp.MustCompile(`^(0|[1-9][0-9]{0,6})(\.[0-9]{1,2})?$`)

func cents(v *yaml.Node) (int64, error) {
	if v.Kind != yaml.ScalarNode || v.ShortTag() != "!!int" && v.ShortTag() != "!!float" {
		return 0, fmt.Errorf("must be a positive number of dollars, such as 5 or 2.50, not %q", v.Value)
	}
	return ParseDollars(v.Value)
}

// names reads a list of strings, never nil. A nil form takes any that is not
// empty.
func names(v *yaml.Node, what string, form *regexp.Regexp) ([]string, error) {
	out := []string{}
	if v.Kind != yaml.SequenceNode || v.Decode(&out) != nil {
		return nil, fmt.Errorf("must be a list of %s", what)
	}
	for i, s := range out {
		switch {
		case v.Content[i].ShortTag() != "!!str":
			return nil, fmt.Errorf("entry %q is not a string; quote it", s)
		case strings.TrimSpace(s) == "":
			return nil, errors.New("must not have an empty entry")
		case form != nil && !form.MatchString(s):
			return nil, fmt.Errorf("entry %q is not one of %s", s, what)
		}
	}
	return out, nil
}

// writingTools write files. The commands of the last two run beside the shell
// gate, which judges Bash (ADR 0042), so no role gets them.
var (
	writingTools = []string{"Edit", "Write", "NotebookEdit", "MultiEdit"}
	shellTools   = []string{"Bash", "PowerShell", "Monitor"}
)

// checkTool refuses a tool that would give a role more than knowledge.
func checkTool(role, tool string) error {
	i := slices.Index(RoleNames(), role)
	switch {
	case slices.Contains(writingTools, tool) && !roles[i].edits:
		return fmt.Errorf("cannot add %s: it writes files, and the role %s changes none", tool, role)
	case tool == "Bash" && role == "doctor", tool != "Bash" && slices.Contains(shellTools, tool):
		return fmt.Errorf("cannot add %s: it runs commands that the shell gate does not judge", tool)
	case tool == "Skill":
		return fmt.Errorf("cannot add Skill; set %s to %s", KeySkills, SkillsAll)
	}
	return nil
}

// SetPersonal returns the personal file data with the key of the role set to
// value, and keeps the rest of it. A list is written as in YAML or with
// commas between its entries.
func SetPersonal(data []byte, role, key, value string) ([]byte, error) {
	if err := checkRole(role, true); err != nil {
		return nil, fmt.Errorf("%s: %w", role, err)
	}
	v, err := valueNode(key, value)
	if err != nil {
		return nil, fmt.Errorf("%s.%s: %w", role, key, err)
	}
	if err := new(Role).set(role, key, v); err != nil {
		return nil, fmt.Errorf("%s.%s %w", role, key, err)
	}
	return editPersonal(data, func(roles *yaml.Node) {
		body := child(roles, role)
		if body == nil || body.Kind != yaml.MappingNode {
			drop(roles, role)
			body = &yaml.Node{Kind: yaml.MappingNode}
			put(roles, role, body)
		}
		if old := child(body, key); old != nil {
			*old = *v
			return
		}
		put(body, key, v)
	})
}

// UnsetPersonal returns the personal file data without the key of the role,
// empty when nothing is left in it.
func UnsetPersonal(data []byte, role, key string) ([]byte, error) {
	if err := checkRole(role, true); err != nil {
		return nil, fmt.Errorf("%s: %w", role, err)
	}
	if !slices.Contains(KeysOf(role), key) && !slices.Contains(RoleKeys, key) {
		return nil, fmt.Errorf("%s.%s: the keys of a role are %s", role, key, strings.Join(KeysOf(role), ", "))
	}
	return editPersonal(data, func(roles *yaml.Node) {
		body := child(roles, role)
		if body == nil {
			return
		}
		drop(body, key)
		if len(body.Content) == 0 {
			drop(roles, role)
		}
	})
}

// valueNode is the value of a key as written on a command line.
func valueNode(key, value string) (*yaml.Node, error) {
	value = strings.TrimSpace(value)
	if key == KeyMaxCost {
		if _, err := ParseDollars(value); err != nil {
			return nil, err
		}
		return &yaml.Node{Kind: yaml.ScalarNode, Value: value}, nil
	}
	word := key == KeyEffort || key == KeyAutoResume ||
		key == KeySkills && slices.Contains([]string{SkillsOff, SkillsProject, SkillsAll}, value) ||
		key == KeyCommands && value == CommandsAll
	if word {
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value}, nil
	}
	if strings.HasPrefix(value, "[") {
		var doc yaml.Node
		if err := yaml.Unmarshal([]byte(value), &doc); err != nil {
			return nil, err
		}
		return doc.Content[0], nil
	}
	list := &yaml.Node{Kind: yaml.SequenceNode, Style: yaml.FlowStyle}
	for _, s := range strings.Split(value, ",") {
		list.Content = append(list.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: strings.TrimSpace(s)})
	}
	return list, nil
}

// editPersonal changes the section roles of a personal file. The result is
// valid, whatever the file had before.
func editPersonal(data []byte, edit func(roles *yaml.Node)) ([]byte, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("%s: %w", personalName, err)
	}
	if doc.Kind == 0 {
		doc = yaml.Node{Kind: yaml.DocumentNode, Content: []*yaml.Node{{Kind: yaml.MappingNode}}}
	}
	top := doc.Content[0]
	if top.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("%s: it has only the section roles; correct it by hand", personalName)
	}
	section := child(top, "roles")
	if section == nil || section.Kind != yaml.MappingNode {
		drop(top, "roles")
		section = &yaml.Node{Kind: yaml.MappingNode}
		put(top, "roles", section)
	}
	edit(section)
	if len(section.Content) == 0 {
		drop(top, "roles")
	}
	if len(top.Content) == 0 {
		return nil, nil
	}
	var b bytes.Buffer
	enc := yaml.NewEncoder(&b)
	enc.SetIndent(2)
	if err := errors.Join(enc.Encode(&doc), enc.Close()); err != nil {
		return nil, err
	}
	if _, err := ParsePersonal(b.Bytes()); err != nil {
		return nil, fmt.Errorf("the file has another problem; correct it by hand: %w", err)
	}
	return b.Bytes(), nil
}

func child(m *yaml.Node, key string) *yaml.Node {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return m.Content[i+1]
		}
	}
	return nil
}

func put(m *yaml.Node, key string, v *yaml.Node) {
	m.Content = append(m.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key}, v)
}

func drop(m *yaml.Node, key string) {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			m.Content = slices.Delete(m.Content, i, i+2)
			return
		}
	}
}

// renderRoles writes the section roles.
func renderRoles(b *bytes.Buffer, all map[string]Role) {
	if len(all) == 0 {
		return
	}
	b.WriteString("\n# What the sessions of a role start with beside the defaults of bfc; bfc config shows it.\nroles:\n")
	for _, name := range RoleNames() {
		r, ok := all[name]
		if !ok {
			continue
		}
		fmt.Fprintf(b, "  %s:\n", name)
		if r.Effort != "" {
			fmt.Fprintf(b, "    %s: %s\n", KeyEffort, r.Effort)
		}
		if r.Skills != "" {
			fmt.Fprintf(b, "    %s: %s\n", KeySkills, quote(r.Skills))
		}
		if r.AllCommands {
			fmt.Fprintf(b, "    %s: %s\n", KeyCommands, CommandsAll)
		}
		lists := map[string][]string{KeySkills: r.SkillNames, KeyTools: r.Tools, KeyMCP: r.MCP, KeyCommands: r.Commands}
		for _, key := range slices.Sorted(maps.Keys(lists)) {
			switch entries := lists[key]; {
			case entries == nil:
			case len(entries) == 0:
				fmt.Fprintf(b, "    %s: []\n", key)
			default:
				fmt.Fprintf(b, "    %s:\n", key)
				for _, e := range entries {
					fmt.Fprintf(b, "      - %s\n", quote(e))
				}
			}
		}
	}
}
