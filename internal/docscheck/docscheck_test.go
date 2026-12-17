package docscheck

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// repoRoot is the repository root, seen from this package.
const repoRoot = "../.."

// writeFile writes content to rel under root, making its folders.
func writeFile(t *testing.T, root, rel, content string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// fixture returns a root with an AGENTS.md of agentWords words, an empty
// docs index and no other pages, so only the case under test can fail.
func fixture(t *testing.T, agentWords int) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, root, "AGENTS.md", strings.Repeat("word ", agentWords))
	writeFile(t, root, "docs/README.md", "# Docs\n")
	return root
}

// expectProblem fails unless one problem contains every part.
func expectProblem(t *testing.T, problems []string, parts ...string) {
	t.Helper()
	for _, p := range problems {
		ok := true
		for _, part := range parts {
			if !strings.Contains(p, part) {
				ok = false
				break
			}
		}
		if ok {
			return
		}
	}
	t.Errorf("no problem contains all of %q; problems: %q", parts, problems)
}

func TestRealRepositoryPasses(t *testing.T) {
	t.Parallel()
	if problems := Problems(repoRoot); len(problems) > 0 {
		t.Errorf("the repository fails its own docs check:\n%s", strings.Join(problems, "\n"))
	}
}

func TestAgentsMemoryAtTheLimitPasses(t *testing.T) {
	t.Parallel()
	expectNoProblem(t, Problems(fixture(t, 1500)), "AGENTS.md")
}

func TestAgentsMemoryOverTheLimitFails(t *testing.T) {
	t.Parallel()
	problems := Problems(fixture(t, 1501))
	expectProblem(t, problems, "AGENTS.md", "1,500")
}

func TestDuplicateADRNumberFailsNamingBothFiles(t *testing.T) {
	t.Parallel()
	root := fixture(t, 10)
	writeFile(t, root, "docs/adr/0023-first.md", "# ADR 0023: first\n")
	writeFile(t, root, "docs/adr/0023-second.md", "# ADR 0023: second\n")
	problems := Problems(root)
	expectProblem(t, problems, "docs/adr/0023-first.md", "docs/adr/0023-second.md", "renumber")
}

func TestUniqueADRNumbersPass(t *testing.T) {
	t.Parallel()
	root := fixture(t, 10)
	writeFile(t, root, "docs/adr/0023-first.md", "# ADR 0023: first\n")
	writeFile(t, root, "docs/adr/0024-second.md", "# ADR 0024: second\n")
	expectNoProblem(t, Problems(root), "both have number")
}

func TestPageMissingFromIndexFails(t *testing.T) {
	t.Parallel()
	root := fixture(t, 10)
	writeFile(t, root, "docs/guide.md", "# Guide\n")
	expectProblem(t, Problems(root), "docs/guide.md", "docs/README.md", "add")
}

func TestIndexedPagePasses(t *testing.T) {
	t.Parallel()
	root := fixture(t, 10)
	writeFile(t, root, "docs/guide.md", "# Guide\n")
	writeFile(t, root, "docs/README.md", "- [`guide.md`](guide.md): the guide.\n")
	expectNoProblem(t, Problems(root), "docs/guide.md")
}

func TestIndexedPageThatDoesNotExistFails(t *testing.T) {
	t.Parallel()
	root := fixture(t, 10)
	writeFile(t, root, "docs/README.md", "- [`gone.md`](gone.md): a page that was removed.\n")
	expectProblem(t, Problems(root), "docs/gone.md", "docs/README.md", "does not exist")
}

// expectNoProblem fails when any problem contains part.
func expectNoProblem(t *testing.T, problems []string, part string) {
	t.Helper()
	for _, p := range problems {
		if strings.Contains(p, part) {
			t.Errorf("unexpected problem: %s", p)
		}
	}
}
