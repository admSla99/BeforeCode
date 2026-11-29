package core

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// Heading is a heading of plan.md with its GitHub-style anchor, the part
// after "plan.md#" in a ref.
type Heading struct {
	Level  int // 1 for #, 2 for ##, …
	Text   string
	Anchor string
}

// atxHeading matches a Markdown heading of any level; the closing #s are
// not part of its text.
var atxHeading = regexp.MustCompile(`^ {0,3}(#{1,6})(?:[ \t]+(.*?))?(?:[ \t]+#+)?[ \t]*$`)

// Headings returns the headings of plan.md in order, outside code blocks
// and HTML comments, each with the anchor GitHub gives it: lower case,
// spaces to "-", everything but letters, digits, "-" and "_" dropped; a
// repeated anchor gets "-1", "-2", … (the alphabet of refAnchor).
func Headings(plan []byte) []Heading {
	var out []Heading
	used := map[string]int{}
	inComment, inFence := false, false
	for _, line := range strings.Split(strings.ReplaceAll(string(plan), "\r\n", "\n"), "\n") {
		trimmed := strings.TrimSpace(line)
		if !inComment && (strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~")) {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		if inComment || strings.HasPrefix(trimmed, "<!--") {
			inComment = !strings.Contains(line, "-->")
			continue
		}
		m := atxHeading.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		text := strings.TrimSpace(m[2])
		base := slug(text)
		anchor := base
		if n, ok := used[base]; ok {
			anchor = base + "-" + strconv.Itoa(n)
			used[base] = n + 1
		} else {
			used[base] = 1
		}
		out = append(out, Heading{Level: len(m[1]), Text: text, Anchor: anchor})
	}
	return out
}

// slug is the GitHub anchor of a heading text, before duplicates are
// numbered.
func slug(text string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(text) {
		switch {
		case r == ' ':
			b.WriteRune('-')
		case r == '-' || r == '_' || unicode.IsLetter(r) || unicode.IsNumber(r):
			b.WriteRune(r)
		}
	}
	return b.String()
}

// StaleRef reports whether ref names a part of plan.md that plan no longer
// has: plan.md#<anchor> whose heading is gone, or plan.md#AC-<n> whose
// criterion is gone. intent.md, plan.md and checks/<ULID> are never stale
// here, nor is a ref that is not of the form plan.md#….
func StaleRef(ref string, plan []byte) bool {
	anchor, ok := strings.CutPrefix(ref, "plan.md#")
	if !ok {
		return false
	}
	if strings.HasPrefix(anchor, "AC-") {
		for _, id := range AcceptanceCriteria(plan) {
			if id == anchor {
				return false
			}
		}
		return true
	}
	for _, h := range Headings(plan) {
		if h.Anchor == anchor {
			return false
		}
	}
	return true
}
