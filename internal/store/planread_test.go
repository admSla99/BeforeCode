package store_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/admSla99/BeforeCode/internal/store"
)

// Plan bfc-pn5b: ReadFile answers as Read does.
func TestReadFileAnswersAsReadDoes(t *testing.T) {
	t.Parallel()
	s := open(t, newRepo(t))
	ctx := context.Background()
	if _, err := s.ReadFile(ctx, "a/intent.md"); !errors.Is(err, store.ErrNotInitialised) {
		t.Fatalf("ReadFile without the ref: %v, want ErrNotInitialised", err)
	}
	const content = "two\nlines\n\n"
	if _, err := s.Write(ctx, "msg", map[string][]byte{"a/intent.md": []byte(content), "a/empty": nil}); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]string{"a/intent.md": content, "a/empty": ""} {
		if got, err := s.ReadFile(ctx, path); err != nil || string(got) != want {
			t.Errorf("ReadFile(%q) = %q, %v, want %q", path, got, err, want)
		}
	}
	for _, path := range []string{"a/plan.md", "a"} {
		if _, err := s.ReadFile(ctx, path); !errors.Is(err, store.ErrNotFound) {
			t.Errorf("ReadFile(%q) error = %v, want ErrNotFound", path, err)
		}
	}
}

// Plan bfc-pn5b: the local and the remote-tracking branches come from one
// listing.
func TestBranchesListsLocalAndRemoteTrackingBranches(t *testing.T) {
	t.Parallel()
	dir := newRepo(t)
	for _, ref := range []string{"refs/heads/topic/one", "refs/remotes/origin/main", "refs/remotes/origin/topic/two", "refs/remotes/other/three"} {
		git(t, dir, "update-ref", ref, "HEAD")
	}
	git(t, dir, "symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/main")
	s := open(t, dir)

	local, theirs, err := s.Branches(context.Background(), "origin")
	if err != nil || !slices.Equal(local, []string{"main", "topic/one"}) || !slices.Equal(theirs, []string{"main", "topic/two"}) {
		t.Errorf("Branches(origin) = %q, %q, %v", local, theirs, err)
	}
	local, theirs, err = s.Branches(context.Background(), "")
	if err != nil || !slices.Equal(local, []string{"main", "topic/one"}) || theirs != nil {
		t.Errorf("Branches without a remote = %q, %q, %v", local, theirs, err)
	}
}
