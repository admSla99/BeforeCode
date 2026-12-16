package config

import (
	"errors"
	"path"
	"strings"
)

// The patterns of claude.exempt (version 7, plan bfc-94vc) are globs
// matched against a file's path from the repository root, with / as the
// separator: *, ? and [...] match within one segment (path.Match), **
// matches any number of segments, also none, and a trailing / means
// everything under that directory. A pattern without the trailing / matches
// a file with that path and every file under a directory with that path.

// Exempted reports whether rel, a slash-separated path relative to the
// repository root, matches an entry of claude.exempt. foldCase makes the
// match ignore case, for file systems that usually do.
func (c Config) Exempted(rel string, foldCase bool) bool {
	if foldCase {
		rel = strings.ToLower(rel)
	}
	segs := strings.Split(rel, "/")
	for _, p := range c.Exempt {
		if foldCase {
			p = strings.ToLower(p)
		}
		if exemptMatch(p, segs) {
			return true
		}
	}
	return false
}

// exemptMatch reports whether pattern matches the path segs or one of its
// directories.
func exemptMatch(pattern string, segs []string) bool {
	dirOnly := strings.HasSuffix(pattern, "/")
	pat := strings.Split(strings.TrimSuffix(pattern, "/"), "/")
	for k := 1; k <= len(segs); k++ {
		if dirOnly && k == len(segs) {
			break // the path itself is a file, not a directory under the pattern
		}
		if matchSegments(pat, segs[:k]) {
			return true
		}
	}
	return false
}

// matchSegments reports whether the pattern segments pat match the path
// segments segs exactly; ** matches zero or more of them.
func matchSegments(pat, segs []string) bool {
	if len(pat) == 0 {
		return len(segs) == 0
	}
	if pat[0] == "**" {
		for i := 0; i <= len(segs); i++ {
			if matchSegments(pat[1:], segs[i:]) {
				return true
			}
		}
		return false
	}
	if len(segs) == 0 {
		return false
	}
	ok, err := path.Match(pat[0], segs[0])
	return err == nil && ok && matchSegments(pat[1:], segs[1:])
}

// checkExempt reports what is wrong with a claude.exempt entry, or nil.
func checkExempt(pattern string) error {
	switch {
	case pattern == "":
		return errors.New("is empty")
	case strings.HasPrefix(pattern, "/") || len(pattern) >= 2 && pattern[1] == ':' && isLetter(pattern[0]):
		return errors.New("is absolute; write it relative to the repository root")
	case strings.Contains(pattern, `\`):
		return errors.New("contains a backslash; separate directories with /")
	}
	for _, seg := range strings.Split(strings.TrimSuffix(pattern, "/"), "/") {
		if seg == ".." {
			return errors.New("contains a .. segment")
		}
		if _, err := path.Match(seg, ""); err != nil {
			return errors.New("is not a valid glob")
		}
	}
	return nil
}

func isLetter(b byte) bool { return 'a' <= b && b <= 'z' || 'A' <= b && b <= 'Z' }
