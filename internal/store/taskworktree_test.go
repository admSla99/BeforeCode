package store_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/admSla99/BeforeCode/internal/store"
)

// ADR 0048: the worktrees root is <base>/<name>-<hash>, with base from
// BFC_WORKTREES, the name of the clone's directory and a hash that tells
// apart two clones of the same name.
func TestWorktreesRootIsPerCloneBeneathTheBase(t *testing.T) {
	t.Parallel()
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	one := filepath.Join(t.TempDir(), "shop", ".git")
	two := filepath.Join(t.TempDir(), "shop", ".git")
	bare := filepath.Join(t.TempDir(), "shop.git")
	env := []string{store.WorktreesEnv + "=elsewhere", store.WorktreesEnv + "=" + base}

	rootOne, err := store.WorktreesRoot(one, env)
	if err != nil {
		t.Fatal(err)
	}
	rootTwo, _ := store.WorktreesRoot(two, env)
	rootBare, _ := store.WorktreesRoot(bare, env)

	for _, root := range []string{rootOne, rootTwo, rootBare} {
		if filepath.ToSlash(filepath.Dir(root)) != filepath.ToSlash(base) || !strings.HasPrefix(filepath.Base(root), "shop-") {
			t.Errorf("root %s, want %s/shop-<hash>", root, filepath.ToSlash(base))
		}
	}
	if rootOne == rootTwo {
		t.Errorf("two clones named shop share the root %s", rootOne)
	}
	if again, _ := store.WorktreesRoot(one, env); again != rootOne {
		t.Errorf("the root of one clone changed from %s to %s", rootOne, again)
	}
}
