package store_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/admSla99/BeforeCode/internal/store"
)

// at sets the commit time of the next writes through s. It opens s again
// with the dates as its environment rather than calling t.Setenv, so that
// the test can run in parallel.
func at(t *testing.T, s *store.Store, minute int) time.Time {
	t.Helper()
	ts := time.Date(2026, 11, 16, 9, minute, 0, 0, time.UTC)
	*s = *open(t, s.Root(), "GIT_COMMITTER_DATE="+ts.Format(time.RFC3339), "GIT_AUTHOR_DATE="+ts.Format(time.RFC3339))
	return ts
}

func TestEntriesAndReadAtSeeOneCommitWhileTheRefMoves(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := open(t, newRepo(t))
	first, err := s.Write(ctx, "one", map[string][]byte{"plans/a/intent.md": []byte("v1\n"), "format-version": []byte("1\n")})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Write(ctx, "two", map[string][]byte{"plans/a/intent.md": []byte("v2\n"), "plans/b/intent.md": []byte("b\n")}); err != nil {
		t.Fatal(err)
	}

	tip, err := s.Tip(ctx)
	if err != nil || tip == first {
		t.Fatalf("Tip = %q, %v; want the second commit", tip, err)
	}
	got, err := s.Entries(ctx, first, "plans")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Name != "a" || !got[0].Dir || got[0].ID == "" {
		t.Fatalf("Entries(first, plans) = %+v, want only directory a", got)
	}
	now, err := s.Entries(ctx, tip, "plans")
	if err != nil {
		t.Fatal(err)
	}
	if len(now) != 2 || now[0].ID == got[0].ID {
		t.Errorf("Entries(tip, plans) = %+v, want a (changed tree) and b", now)
	}
	files, err := s.Entries(ctx, tip, "plans/a")
	if err != nil || len(files) != 1 || files[0].Name != "intent.md" || files[0].Dir {
		t.Errorf("Entries(tip, plans/a) = %+v, %v", files, err)
	}
	if data, err := s.ReadAt(ctx, first, "plans/a/intent.md"); err != nil || string(data) != "v1\n" {
		t.Errorf("ReadAt(first) = %q, %v; want v1", data, err)
	}
	if _, err := s.Entries(ctx, tip, "plans/missing"); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("Entries of a missing directory: %v, want ErrNotFound", err)
	}
}

func TestTipOfAMissingRef(t *testing.T) {
	t.Parallel()
	s := open(t, newRepo(t))
	if _, err := s.Tip(context.Background()); !errors.Is(err, store.ErrNotInitialised) {
		t.Errorf("Tip = %v, want ErrNotInitialised", err)
	}
}

func TestLastChangedSinceACommitSeesOnlyNewerCommits(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := open(t, newRepo(t))
	t1 := at(t, s, 1)
	write(t, s, "a", map[string]string{"plans/a/intent.md": "a"})
	write(t, s, "b", map[string]string{"plans/b/intent.md": "b"})
	mid, _ := s.Tip(ctx)
	t3 := at(t, s, 3)
	write(t, s, "e", map[string]string{"plans/b/events/x.yaml": "e"})
	tip, _ := s.Tip(ctx)

	all, err := s.LastChanged(ctx, "", tip, "plans")
	if err != nil {
		t.Fatal(err)
	}
	if !all["a"].Equal(t1) || !all["b"].Equal(t3) || len(all) != 2 {
		t.Errorf("LastChanged from the root = %v", all)
	}
	since, err := s.LastChanged(ctx, mid, tip, "plans")
	if err != nil {
		t.Fatal(err)
	}
	if len(since) != 1 || !since["b"].Equal(t3) {
		t.Errorf("LastChanged since mid = %v, want only b", since)
	}
	if ok, err := s.IsAncestor(ctx, mid, tip); !ok || err != nil {
		t.Errorf("IsAncestor(mid, tip) = %v, %v", ok, err)
	}
	if ok, err := s.IsAncestor(ctx, tip, mid); ok || err != nil {
		t.Errorf("IsAncestor(tip, mid) = %v, %v", ok, err)
	}
}

func TestCommonDirIsTheAbsoluteGitDirectory(t *testing.T) {
	t.Parallel()
	dir := newRepo(t)
	got, err := open(t, dir).CommonDir(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	want, _ := filepath.EvalSymlinks(filepath.Join(dir, ".git"))
	if g, _ := filepath.EvalSymlinks(got); g != want {
		t.Errorf("CommonDir = %q, want %q", got, want)
	}
}

func TestHasUncommittedChangesSeesStagedModifiedAndUntrackedFilesButNotIgnoredOnes(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	writeAt := func(t *testing.T, dir, name, text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		name   string
		change func(t *testing.T, dir string)
		want   bool
	}{
		{"clean", func(*testing.T, string) {}, false},
		{"modified", func(t *testing.T, dir string) { writeAt(t, dir, "README.md", "changed\n") }, true},
		{"staged", func(t *testing.T, dir string) {
			writeAt(t, dir, "new.txt", "new\n")
			git(t, dir, "add", "new.txt")
		}, true},
		{"untracked", func(t *testing.T, dir string) { writeAt(t, dir, "wip.txt", "draft\n") }, true},
		{"ignored only", func(t *testing.T, dir string) {
			writeAt(t, dir, ".gitignore", "*.log\n")
			git(t, dir, "add", ".gitignore")
			git(t, dir, "commit", "-q", "-m", "ignore logs")
			writeAt(t, dir, "debug.log", "noise\n")
		}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := newRepo(t)
			// A configuration that hides untracked files must not hide them here.
			git(t, dir, "config", "status.showUntrackedFiles", "no")
			tc.change(t, dir)
			got, err := open(t, dir).HasUncommittedChanges(ctx)
			if err != nil || got != tc.want {
				t.Errorf("HasUncommittedChanges = %v, %v; want %v", got, err, tc.want)
			}
		})
	}
}

func TestBlobsReadsManyFilesInOneGo(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := open(t, newRepo(t))
	if _, err := s.Write(ctx, "files", map[string][]byte{"a": []byte("first\n"), "b": {}, "c": []byte("line\nwith\x00nul")}); err != nil {
		t.Fatal(err)
	}
	tip, _ := s.Tip(ctx)
	entries, err := s.Entries(ctx, tip, "")
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	byName := map[string]string{}
	for _, e := range entries {
		ids = append(ids, e.ID)
		byName[e.Name] = e.ID
	}
	got, err := s.Blobs(ctx, ids)
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{"a": "first\n", "b": "", "c": "line\nwith\x00nul"} {
		if b, ok := got[byName[name]]; !ok || string(b) != want {
			t.Errorf("blob %s = %q (found %v), want %q", name, b, ok, want)
		}
	}
	if _, err := s.Blobs(ctx, []string{strings.Repeat("0", 40)}); err == nil {
		t.Error("Blobs of a missing object succeeded")
	}
	if got, err := s.Blobs(ctx, nil); err != nil || len(got) != 0 {
		t.Errorf("Blobs(nil) = %v, %v", got, err)
	}
}

// gitStarts counts the git processes recorded in a GIT_TRACE file.
func gitStarts(t *testing.T, trace string) int {
	t.Helper()
	data, err := os.ReadFile(trace)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	return strings.Count(string(data), "trace: built-in: git ")
}

// AC-2: EntriesBeneath lists a directory of a commit recursively, trees
// included, with one git process, and a missing directory is ErrNotFound.
func TestEntriesBeneathListsADirectoryRecursivelyWithOneGitStart(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	trace := filepath.Join(t.TempDir(), "trace")
	s := open(t, newRepo(t), "GIT_TRACE="+trace)
	if _, err := s.Write(ctx, "files", map[string][]byte{
		"format-version":                   []byte("2\n"),
		"plans/a/intent.md":                []byte("a\n"),
		"plans/a/events/1.yaml":            []byte("e\n"),
		"plans/a/events/deep/x":            []byte("x\n"),
		"plans/b c/ünïcode name.md":        []byte("u\n"),
		"plans/top":                        []byte("t\n"),
		"plansx/not beneath plans":         []byte("n\n"),
		"other/plans/also not beneath one": []byte("n\n"),
	}); err != nil {
		t.Fatal(err)
	}
	tip, err := s.Tip(ctx)
	if err != nil {
		t.Fatal(err)
	}

	before := gitStarts(t, trace)
	got, err := s.EntriesBeneath(ctx, tip, "plans")
	if err != nil {
		t.Fatal(err)
	}
	if n := gitStarts(t, trace) - before; n != 1 {
		t.Errorf("EntriesBeneath started %d git processes, want 1", n)
	}
	var lines []string
	for _, e := range got {
		if e.ID == "" {
			t.Errorf("entry %q has no object ID", e.Name)
		}
		kind := "file"
		if e.Dir {
			kind = "dir"
		}
		lines = append(lines, kind+" "+e.Name)
	}
	want := []string{
		"dir a",
		"dir a/events",
		"file a/events/1.yaml",
		"dir a/events/deep",
		"file a/events/deep/x",
		"file a/intent.md",
		"dir b c",
		"file b c/ünïcode name.md",
		"file top",
	}
	if strings.Join(lines, "\n") != strings.Join(want, "\n") {
		t.Errorf("EntriesBeneath(plans) =\n%s\nwant\n%s", strings.Join(lines, "\n"), strings.Join(want, "\n"))
	}

	// The tree IDs are those Entries gives, so the index can compare them.
	direct, err := s.Entries(ctx, tip, "plans")
	if err != nil {
		t.Fatal(err)
	}
	ids := map[string]string{}
	for _, e := range got {
		ids[e.Name] = e.ID
	}
	for _, e := range direct {
		if ids[e.Name] != e.ID {
			t.Errorf("ID of %s = %s, want %s as Entries gives it", e.Name, ids[e.Name], e.ID)
		}
	}
	blobs, err := s.Blobs(ctx, []string{ids["b c/ünïcode name.md"]})
	if err != nil || string(blobs[ids["b c/ünïcode name.md"]]) != "u\n" {
		t.Errorf("blob of the non-ASCII name = %q, %v", blobs, err)
	}

	for _, dir := range []string{"missing", "plans/missing", "plans/top"} {
		before := gitStarts(t, trace)
		if _, err := s.EntriesBeneath(ctx, tip, dir); !errors.Is(err, store.ErrNotFound) {
			t.Errorf("EntriesBeneath(%s) = %v, want ErrNotFound", dir, err)
		}
		if n := gitStarts(t, trace) - before; n != 1 {
			t.Errorf("EntriesBeneath(%s) started %d git processes, want 1", dir, n)
		}
	}

	nested, err := s.EntriesBeneath(ctx, tip, "plans/a/events/")
	if err != nil || len(nested) != 3 || nested[0].Name != "1.yaml" || nested[1].Name != "deep" || nested[2].Name != "deep/x" {
		t.Errorf("EntriesBeneath(plans/a/events/) = %+v, %v", nested, err)
	}
	root, err := s.EntriesBeneath(ctx, tip, "")
	if err != nil || len(root) != len(want)+7 || root[0].Name != "format-version" {
		t.Errorf("EntriesBeneath of the root = %+v, %v", root, err)
	}
}
