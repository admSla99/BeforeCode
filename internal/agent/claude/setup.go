package claude

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
)

// The project files that bfc setup claude writes (ADR 0010), relative to
// the repository root, with slashes.
const (
	SettingsPath = ".claude/settings.json"
	SkillPath    = ".claude/skills/beforecode/SKILL.md"
)

// Skill is the beforecode skill, which points Claude Code to bfc prime
// (ADR 0008). It ships in the binary and bfc setup claude rewrites the
// repository's copy on every run, so it matches the installed bfc.
//
//go:embed SKILL.md
var Skill []byte

// SkillMatches reports whether data is this binary's Skill. Line endings
// do not count, so a checkout with CRLF matches.
func SkillMatches(data []byte) bool {
	return bytes.Equal(bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n")), Skill)
}

// HookArgs are the arguments of bfc that Claude Code runs as the
// PreToolUse hook.
const HookArgs = "hook pre-tool-use"

// HookMatcher names the Claude Code tools that edit files, which bfc's hook
// checks (ADR 0011).
const HookMatcher = "Edit|Write|MultiEdit|NotebookEdit"

// ShellHookArgs are the arguments of bfc that Claude Code runs as the
// PreToolUse hook on Bash, the shell gate of the sessions bfc starts
// (ADR 0042).
const ShellHookArgs = "hook shell"

// ShellHookMatcher names the Claude Code tool that runs shell commands.
const ShellHookMatcher = "Bash"

// PromptHookArgs are the arguments of bfc that Claude Code runs as the
// UserPromptSubmit hook, which keeps the developer's messages for the Gates
// in their words (ADR 0049).
const PromptHookArgs = "hook prompt"

// PromptHookBinary is HookBinary for the UserPromptSubmit hook.
func PromptHookBinary(command string) (string, bool) { return binaryOf(command, PromptHookArgs) }

// HookBinary returns the bfc binary that command runs as the PreToolUse
// hook, such as "bfc" or a quoted path to bfc.exe, and false when command
// is not bfc's hook.
func HookBinary(command string) (string, bool) { return binaryOf(command, HookArgs) }

// ShellHookBinary is HookBinary for the shell gate.
func ShellHookBinary(command string) (string, bool) { return binaryOf(command, ShellHookArgs) }

func binaryOf(command, args string) (string, bool) {
	bin, ok := strings.CutSuffix(strings.TrimSpace(command), " "+args)
	bin = strings.Trim(strings.TrimSpace(bin), `"'`)
	if !ok || strings.TrimSuffix(filepath.Base(filepath.FromSlash(bin)), ".exe") != "bfc" {
		return "", false
	}
	return bin, true
}

// Hook is a PreToolUse entry of the settings that runs bfc's hook.
type Hook struct {
	Matcher string // the tools it runs for
	Command string // such as "bfc hook pre-tool-use"
}

// CoversEdits reports whether the hook runs for every tool in HookMatcher.
// An empty matcher or "*" runs for every tool.
func (h Hook) CoversEdits() bool {
	if h.Matcher == "" || h.Matcher == "*" {
		return true
	}
	tools := strings.Split(h.Matcher, "|")
	for _, t := range strings.Split(HookMatcher, "|") {
		if !slices.Contains(tools, t) {
			return false
		}
	}
	return true
}

// CoversShell reports whether the hook runs for Bash. An empty matcher or
// "*" runs for every tool.
func (h Hook) CoversShell() bool {
	return h.Matcher == "" || h.Matcher == "*" || slices.Contains(strings.Split(h.Matcher, "|"), ShellHookMatcher)
}

// preToolUse is the part of a PreToolUse entry of the settings that bfc
// reads.
type preToolUse struct {
	Matcher string        `json:"matcher"`
	Hooks   []hookCommand `json:"hooks"`
}

type hookCommand struct {
	Type    string `json:"type"`
	Command string `json:"command"`
}

// hook returns the entry as bfc's Hook, false when it does not run it.
// binary is HookBinary or ShellHookBinary.
func (e preToolUse) hook(binary func(string) (string, bool)) (Hook, bool) {
	for _, h := range e.Hooks {
		if _, ok := binary(h.Command); ok {
			return Hook{e.Matcher, h.Command}, true
		}
	}
	return Hook{}, false
}

// FindHook returns the first PreToolUse entry of the settings in data that
// runs bfc's hook, false when there is none. It fails when data is not
// valid JSON.
func FindHook(data []byte) (Hook, bool, error) { return findHook(data, HookBinary) }

// FindShellHook is FindHook for the shell gate, bfc hook shell.
func FindShellHook(data []byte) (Hook, bool, error) { return findHook(data, ShellHookBinary) }

// FindPromptHook is FindHook for the UserPromptSubmit entry, which has no
// matcher.
func FindPromptHook(data []byte) (Hook, bool, error) {
	return findHookOf(data, "UserPromptSubmit", PromptHookBinary)
}

// Denied returns the rules among rules that permissions.deny of the
// settings in data has.
func Denied(data []byte, rules []string) ([]string, error) {
	var settings struct {
		Permissions struct {
			Deny []string `json:"deny"`
		} `json:"permissions"`
	}
	if err := json.Unmarshal(data, &settings); err != nil {
		return nil, err
	}
	var out []string
	for _, r := range rules {
		if slices.Contains(settings.Permissions.Deny, r) {
			out = append(out, r)
		}
	}
	return out, nil
}

func findHook(data []byte, binary func(string) (string, bool)) (Hook, bool, error) {
	return findHookOf(data, "PreToolUse", binary)
}

func findHookOf(data []byte, event string, binary func(string) (string, bool)) (Hook, bool, error) {
	var settings struct {
		Hooks map[string]json.RawMessage `json:"hooks"`
	}
	if err := json.Unmarshal(data, &settings); err != nil {
		return Hook{}, false, err
	}
	var entries []preToolUse
	if raw, ok := settings.Hooks[event]; ok {
		if err := json.Unmarshal(raw, &entries); err != nil {
			return Hook{}, false, err
		}
	}
	for _, e := range entries {
		if h, ok := e.hook(binary); ok {
			return h, true, nil
		}
	}
	return Hook{}, false, nil
}

// BashRule is the permission rule for the bfc command name.
func BashRule(name string) string { return "Bash(bfc " + name + ":*)" }

// Rules are what bfc setup claude puts into the settings besides the hook
// for HookMatcher: the hook's command and the permissions.
type Rules struct {
	Command string   // the hook, such as "bfc hook pre-tool-use"
	Shell   string   // the shell gate, such as "bfc hook shell"; empty adds none
	Prompt  string   // the UserPromptSubmit hook, "bfc hook prompt"; empty adds none
	Allow   []string // permissions.allow, such as "Bash(bfc prime:*)"
	Deny    []string // permissions.deny
	Drop    []string // rules an earlier bfc wrote into permissions.deny
}

// Change is one thing MergeSettings changed: what it did ("added",
// "updated") and to what.
type Change struct{ Action, What string }

// MergeSettings adds the rules to the Claude Code settings in data (empty
// for a new file) and returns the new settings and what it changed.
// Everything else in data stays as it was, in its order. A PreToolUse entry
// that already runs bfc's hook, through any path to bfc, is the hook: when
// its matcher leaves out a tool of HookMatcher, the matcher is set to
// HookMatcher rather than a second entry added. When nothing is missing, it
// returns data unchanged and no changes.
func MergeSettings(data []byte, r Rules) ([]byte, []Change, error) {
	settings := object{}
	if len(bytes.TrimSpace(data)) > 0 {
		var err error
		if settings, err = parseObject(data); err != nil {
			return nil, nil, err
		}
	}
	changes, err := mergeHook(&settings, hookKind{"PreToolUse", r.Command, HookBinary, HookMatcher, Hook.CoversEdits})
	if err != nil {
		return nil, nil, err
	}
	if r.Shell != "" {
		more, err := mergeHook(&settings, hookKind{"PreToolUse", r.Shell, ShellHookBinary, ShellHookMatcher, Hook.CoversShell})
		if err != nil {
			return nil, nil, err
		}
		changes = append(changes, more...)
	}
	if r.Prompt != "" {
		more, err := mergeHook(&settings, hookKind{"UserPromptSubmit", r.Prompt, PromptHookBinary, "", func(Hook) bool { return true }})
		if err != nil {
			return nil, nil, err
		}
		changes = append(changes, more...)
	}
	dropped, err := dropDenied(&settings, r.Drop)
	if err != nil {
		return nil, nil, err
	}
	changes = append(changes, dropped...)
	perms, err := mergePermissions(&settings, r.Allow, r.Deny)
	if err != nil {
		return nil, nil, err
	}
	changes = append(changes, perms...)
	if len(changes) == 0 {
		return data, nil, nil
	}
	var out bytes.Buffer
	if err := json.Indent(&out, settings.marshal(), "", "  "); err != nil {
		return nil, nil, err
	}
	out.WriteByte('\n')
	return out.Bytes(), changes, nil
}

// hookKind is one of the hooks of bfc: the event it runs on, the command
// that runs it, how to recognise a command that runs it, the tools it is for
// ("" for an event without tools) and whether an entry's matcher covers them.
type hookKind struct {
	event   string
	command string
	binary  func(string) (string, bool)
	matcher string
	covers  func(Hook) bool
}

// mergeHook makes the hooks of k.event run k.command for k.matcher.
func mergeHook(settings *object, k hookKind) ([]Change, error) {
	command, matcher := k.command, k.matcher
	hooks, err := settings.object("hooks")
	if err != nil {
		return nil, err
	}
	entries, err := hooks.array("hooks", k.event)
	if err != nil {
		return nil, err
	}
	var change Change
	var h Hook
	i := slices.IndexFunc(entries, func(raw json.RawMessage) bool {
		var e preToolUse
		if json.Unmarshal(raw, &e) != nil {
			return false
		}
		var ok bool
		h, ok = e.hook(k.binary)
		return ok
	})
	switch {
	case i < 0:
		entry, err := marshal(struct {
			Matcher string        `json:"matcher,omitempty"`
			Hooks   []hookCommand `json:"hooks"`
		}{matcher, []hookCommand{{"command", command}}})
		if err != nil {
			return nil, err
		}
		entries = append(entries, entry)
		change = Change{"added", "hooks." + k.event + " " + command}
		if matcher != "" {
			change.What += " for " + matcher
		}
	default:
		if k.covers(h) {
			return nil, nil
		}
		entry, err := parseObject(entries[i])
		if err != nil {
			return nil, fmt.Errorf("%q is not a JSON object", "hooks.PreToolUse")
		}
		want, _ := marshal(matcher) // a string always marshals
		entry.set("matcher", want)
		entries[i] = entry.marshal()
		change = Change{"updated", fmt.Sprintf("hooks.PreToolUse %s for %s, was %q", h.Command, matcher, h.Matcher)}
	}
	hooks.setArray(k.event, entries)
	settings.set("hooks", hooks.marshal())
	return []Change{change}, nil
}

// dropDenied removes rules from permissions.deny, exactly as bfc wrote them.
func dropDenied(settings *object, rules []string) ([]Change, error) {
	perms, err := settings.object("permissions")
	if err != nil {
		return nil, err
	}
	items, err := perms.array("permissions", "deny")
	if err != nil {
		return nil, err
	}
	var changes []Change
	kept := slices.DeleteFunc(items, func(raw json.RawMessage) bool {
		var s string
		if json.Unmarshal(raw, &s) != nil || !slices.Contains(rules, s) {
			return false
		}
		changes = append(changes, Change{"removed", "permissions.deny " + s})
		return true
	})
	if len(changes) > 0 {
		perms.setArray("deny", kept)
		settings.set("permissions", perms.marshal())
	}
	return changes, nil
}

// mergePermissions adds the rules missing from permissions.allow and
// permissions.deny.
func mergePermissions(settings *object, allow, deny []string) ([]Change, error) {
	perms, err := settings.object("permissions")
	if err != nil {
		return nil, err
	}
	var changes []Change
	for _, list := range []struct {
		key   string
		rules []string
	}{{"allow", allow}, {"deny", deny}} {
		items, err := perms.array("permissions", list.key)
		if err != nil {
			return nil, err
		}
		have := make([]string, 0, len(items))
		for _, raw := range items {
			var s string
			if json.Unmarshal(raw, &s) == nil {
				have = append(have, s)
			}
		}
		n := len(items)
		for _, rule := range list.rules {
			if slices.Contains(have, rule) {
				continue
			}
			raw, err := marshal(rule)
			if err != nil {
				return nil, err
			}
			items = append(items, raw)
			have = append(have, rule)
			changes = append(changes, Change{"added", "permissions." + list.key + " " + rule})
		}
		if len(items) > n {
			perms.setArray(list.key, items)
		}
	}
	if len(changes) > 0 {
		settings.set("permissions", perms.marshal())
	}
	return changes, nil
}

// object is a JSON object that keeps the order of its members and the
// text of their values, so a merge changes only what it adds.
type object []member

type member struct {
	key string
	val json.RawMessage
}

// parseObject reads a JSON object. It fails with what is wrong: data that
// is not valid JSON, or valid JSON that is not an object.
func parseObject(data []byte) (object, error) {
	if !json.Valid(data) {
		var v any
		err := json.Unmarshal(data, &v)
		return nil, fmt.Errorf("not valid JSON: %w", err)
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	if tok, _ := dec.Token(); tok != json.Delim('{') {
		return nil, errors.New("not a JSON object")
	}
	var o object
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return nil, err
		}
		var val json.RawMessage
		if err := dec.Decode(&val); err != nil {
			return nil, err
		}
		o = append(o, member{tok.(string), val})
	}
	return o, nil
}

func (o object) get(key string) (json.RawMessage, bool) {
	for _, m := range o {
		if m.key == key {
			return m.val, true
		}
	}
	return nil, false
}

func (o *object) set(key string, val json.RawMessage) {
	for i, m := range *o {
		if m.key == key {
			(*o)[i].val = val
			return
		}
	}
	*o = append(*o, member{key, val})
}

// object returns the member key as an object, empty when it is missing.
func (o object) object(key string) (object, error) {
	raw, ok := o.get(key)
	if !ok {
		return object{}, nil
	}
	sub, err := parseObject(raw)
	if err != nil {
		return nil, fmt.Errorf("%q is not a JSON object", key)
	}
	return sub, nil
}

// array returns the member key as an array, empty when it is missing; path
// names it in an error.
func (o object) array(path ...string) ([]json.RawMessage, error) {
	raw, ok := o.get(path[len(path)-1])
	if !ok {
		return nil, nil
	}
	var items []json.RawMessage
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, fmt.Errorf("%q is not a JSON array", strings.Join(path, "."))
	}
	return items, nil
}

func (o *object) setArray(key string, items []json.RawMessage) {
	var b bytes.Buffer
	b.WriteByte('[')
	for i, it := range items {
		if i > 0 {
			b.WriteByte(',')
		}
		b.Write(it)
	}
	b.WriteByte(']')
	o.set(key, b.Bytes())
}

func (o object) marshal() json.RawMessage {
	var b bytes.Buffer
	b.WriteByte('{')
	for i, m := range o {
		if i > 0 {
			b.WriteByte(',')
		}
		key, _ := marshal(m.key) // a string always marshals
		b.Write(key)
		b.WriteByte(':')
		b.Write(m.val)
	}
	b.WriteByte('}')
	return b.Bytes()
}

// marshal is json.Marshal without escaping <, > and &, which Claude Code
// settings do not need.
func marshal(v any) (json.RawMessage, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimRight(b.Bytes(), "\n"), nil
}
