// Package docscheck holds the repository's rules for its own documents: the
// size of AGENTS.md, the numbers of the ADRs and the docs index. CI runs it as
// a Go test (go test ./... in .github/workflows/ci.yml).
package docscheck

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// maxAgentWords is the most words AGENTS.md may have (issue #210).
const maxAgentWords = 1500

var (
	adrFile = regexp.MustCompile(`^(\d{4})-.*\.md$`)
	// link matches the target of a Markdown link, `](target)`.
	link = regexp.MustCompile(`\]\(([^)\s]+)\)`)
)

// Problems returns one message per broken rule of the repository's documents
// under root. Each message names the file and what makes the check pass.
func Problems(root string) []string {
	var problems []string
	problems = append(problems, agentsProblems(root)...)
	problems = append(problems, adrProblems(root)...)
	problems = append(problems, indexProblems(root)...)
	return problems
}

func agentsProblems(root string) []string {
	data, err := os.ReadFile(filepath.Join(root, "AGENTS.md"))
	if err != nil {
		return []string{fmt.Sprintf("AGENTS.md cannot be read (%v); the check needs it at the repository root", err)}
	}
	n := len(strings.Fields(string(data)))
	if n <= maxAgentWords {
		return nil
	}
	return []string{fmt.Sprintf("AGENTS.md has %d words, more than 1,500: move the excess to the page under docs/ that owns it (the table in AGENTS.md says which) and keep AGENTS.md short", n)}
}

func adrProblems(root string) []string {
	entries, err := os.ReadDir(filepath.Join(root, "docs", "adr"))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return []string{fmt.Sprintf("docs/adr cannot be read (%v); the ADRs live there", err)}
	}
	byNumber := map[string][]string{}
	for _, e := range entries {
		if m := adrFile.FindStringSubmatch(e.Name()); m != nil {
			byNumber[m[1]] = append(byNumber[m[1]], "docs/adr/"+e.Name())
		}
	}
	numbers := make([]string, 0, len(byNumber))
	for n := range byNumber {
		numbers = append(numbers, n)
	}
	sort.Strings(numbers)
	var problems []string
	for _, n := range numbers {
		files := byNumber[n]
		if len(files) < 2 {
			continue
		}
		sort.Strings(files)
		problems = append(problems, fmt.Sprintf("%s and %s both have number %s: renumber the later one, %s, to the next free number after the highest in docs/adr", files[0], files[1], n, files[1]))
	}
	return problems
}

func indexProblems(root string) []string {
	docs := filepath.Join(root, "docs")
	pages := map[string]bool{}
	err := filepath.WalkDir(docs, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(docs, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if d.IsDir() || path.Ext(rel) != ".md" || rel == "README.md" {
			return nil
		}
		pages[rel] = true
		return nil
	})
	if err != nil {
		return []string{fmt.Sprintf("docs cannot be read (%v)", err)}
	}

	data, err := os.ReadFile(filepath.Join(docs, "README.md"))
	if err != nil {
		return []string{fmt.Sprintf("docs/README.md cannot be read (%v); it is the docs index and lists every page under docs/ with one line each", err)}
	}
	var problems []string
	listed := map[string]bool{}
	for _, line := range strings.Split(string(data), "\n") {
		if !strings.HasPrefix(strings.TrimSpace(line), "- ") {
			continue
		}
		m := link.FindStringSubmatch(line)
		if m == nil || strings.Contains(m[1], "://") {
			continue
		}
		target := path.Clean(m[1])
		listed[target] = true
		if _, err := os.Stat(filepath.Join(docs, filepath.FromSlash(target))); err != nil {
			problems = append(problems, fmt.Sprintf("docs/README.md lists docs/%s, which does not exist: remove its line from docs/README.md or restore the page", target))
		}
	}
	missing := make([]string, 0)
	for p := range pages {
		if !listed[p] {
			missing = append(missing, p)
		}
	}
	sort.Strings(missing)
	for _, p := range missing {
		problems = append(problems, fmt.Sprintf("docs/%s is not listed in docs/README.md: add one line for it there, saying what the page owns", p))
	}
	return problems
}
