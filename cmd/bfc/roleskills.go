package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/admSla99/BeforeCode/internal/config"
)

// This file has the skills that bfc tells a session of (ADR 0051). The Skill
// tool of Claude Code would also bring every skill of the developer and their
// plugins, which costs as much as the rest of a session's start, so the prompt
// lists those of the repository and the agent reads the file of the one it
// needs.

// roleSkill is one skill of a repository.
type roleSkill struct {
	// name is the name of its directory, as the config names it.
	name, description string
	// path is its file from the root of the repository, with slashes.
	path string
}

// skillDirs are the directories where Claude Code and other agents keep the
// skills of a repository. The first one wins.
var skillDirs = []string{".claude/skills", ".agents/skills"}

// setupSkill is what bfc setup claude writes for the developer's own sessions.
// Those that bfc starts get their instructions from bfc.
const setupSkill = "beforecode"

// roleSkills returns the skills of the repository at root, and what is wrong
// with each file that is none.
func roleSkills(root string) (skills []roleSkill, broken []string) {
	for _, dir := range skillDirs {
		entries, err := os.ReadDir(filepath.Join(root, filepath.FromSlash(dir)))
		if err != nil {
			continue
		}
		for _, e := range entries {
			path := dir + "/" + e.Name() + "/SKILL.md"
			data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(path)))
			if err != nil || e.Name() == setupSkill || slices.ContainsFunc(skills, func(s roleSkill) bool { return s.name == e.Name() }) {
				continue
			}
			head, err := readSkillHead(string(data))
			switch {
			case err != nil:
				broken = append(broken, path+" "+err.Error()+"; no session gets it")
			case !head.Disabled:
				skills = append(skills, roleSkill{e.Name(), head.Description, path})
			}
		}
	}
	return skills, broken
}

// skillHead is what bfc reads of the front matter of a SKILL.md.
type skillHead struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
	// Disabled: only a person may start the skill.
	Disabled bool `yaml:"disable-model-invocation"`
}

// maxSkillDescription is the longest description that the format allows.
const maxSkillDescription = 1024

func readSkillHead(text string) (skillHead, error) {
	text = strings.ReplaceAll(strings.TrimPrefix(text, "\ufeff"), "\r\n", "\n")
	var h skillHead
	rest, ok := strings.CutPrefix(text, "---\n")
	front, _, closed := strings.Cut(rest, "\n---")
	if !ok || !closed {
		return h, errors.New("has no front matter with a name and a description")
	}
	if yaml.Unmarshal([]byte(front), &h) != nil {
		// Many a description has a colon and no quotes, which is no YAML;
		// Claude Code takes it all the same.
		h = skillHead{}
		for _, line := range strings.Split(front, "\n") {
			key, value, _ := strings.Cut(line, ":")
			value = strings.TrimSpace(value)
			switch key {
			case "name":
				h.Name = value
			case "description":
				h.Description = value
			case "disable-model-invocation":
				h.Disabled = value == "true"
			}
		}
	}
	h.Description = clip(h.Description, maxSkillDescription)
	switch {
	case strings.TrimSpace(h.Name) == "":
		return h, errors.New("has no name")
	case h.Description == "":
		return h, errors.New("has no description")
	}
	return h, nil
}

// skillsFor returns those of skills that the settings of a role list in its
// prompt.
func (r roleSettings) skillsFor(skills []roleSkill) []roleSkill {
	if r.Skills == config.SkillsProject {
		return skills
	}
	return slices.DeleteFunc(slices.Clone(skills), func(s roleSkill) bool { return !slices.Contains(r.SkillNames, s.name) })
}

// skillList is the end of a prompt that tells the agent of skills, "" without
// any. It stands in every turn, so a kept session knows a new skill at once.
func skillList(skills []roleSkill) string {
	if len(skills) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("\n\n## Skills of this repository\n\nBefore you do what one of these skills is for, read its file and follow it:\n")
	for _, s := range skills {
		fmt.Fprintf(&b, "\n- %s: %s (`%s`)", s.name, s.description, s.path)
	}
	return b.String()
}
