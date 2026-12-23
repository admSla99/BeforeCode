package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/admSla99/BeforeCode/internal/agent"
	"github.com/admSla99/BeforeCode/internal/agent/claude"
)

// usageRoles are the roles of the usage log, read from its source, so that a
// new one cannot be left out here.
func usageRoles(t *testing.T) []string {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), "usagelog.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var roles []string
	ast.Inspect(f, func(n ast.Node) bool {
		v, ok := n.(*ast.ValueSpec)
		if !ok || !strings.HasPrefix(v.Names[0].Name, "role") {
			return true
		}
		role, err := strconv.Unquote(v.Values[0].(*ast.BasicLit).Value)
		if err != nil {
			t.Fatal(err)
		}
		roles = append(roles, role)
		return true
	})
	return roles
}

// Plan bfc-p4jw AC-2.
func TestEveryRoleHasAnEntryInTheTable(t *testing.T) {
	t.Parallel()
	roles := usageRoles(t)
	if len(roles) < 10 {
		t.Fatalf("read only the roles %q from usagelog.go", roles)
	}
	for _, role := range roles {
		if _, ok := roleTable[role]; !ok {
			t.Errorf("the role %s has no entry in roleTable", role)
		}
	}
	for role := range roleTable {
		if !slices.Contains(roles, role) {
			t.Errorf("roleTable has %s, which the usage log does not know", role)
		}
	}
}

// A session of a role that the table does not know would start with
// everything Claude Code offers.
func TestASessionOfAnUnknownRoleDoesNotStart(t *testing.T) {
	t.Parallel()
	if _, err := usageLog("").start(t.Context(), claude.New(claude.Options{Command: fakeClaude(t)}), work{role: "nosuch"}, agent.Task{Prompt: "go"}); err == nil || !strings.Contains(err.Error(), "nosuch") {
		t.Errorf("start = %v, want an error that names the role", err)
	}
}
