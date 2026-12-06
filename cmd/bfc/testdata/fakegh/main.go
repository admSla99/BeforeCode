// Command fakegh stands in for the GitHub CLI in the tests of cmd/bfc, so
// that no test goes to the network (plan bfc-6ds2). It answers only what bfc
// asks gh:
//
//   - gh auth status: exit 0, or 1 when FAKEGH_AUTH is "fail".
//   - gh pr list --state all [--search <text>] [--head <branch>] --json ...:
//     the pull requests of the JSON file FAKEGH_PRS whose description or head
//     branch contains the search text and whose head branch is the branch.
//   - gh pr view <n> --json ...: that pull request of FAKEGH_PRS.
//
// Each call appends its arguments, one line joined by spaces, to the file
// FAKEGH_LOG when it is set. Anything else exits 2.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type pullRequest struct {
	Number      int    `json:"number"`
	State       string `json:"state"`
	HeadRefName string `json:"headRefName"`
	HeadRefOid  string `json:"headRefOid"`
	Body        string `json:"body"`
}

func main() {
	args := os.Args[1:]
	if log := os.Getenv("FAKEGH_LOG"); log != "" {
		f, err := os.OpenFile(log, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
		if err == nil {
			_, _ = fmt.Fprintln(f, strings.Join(args, " "))
			_ = f.Close()
		}
	}
	switch {
	case len(args) >= 2 && args[0] == "auth" && args[1] == "status":
		if os.Getenv("FAKEGH_AUTH") == "fail" {
			fmt.Fprintln(os.Stderr, "You are not logged into any GitHub hosts. To log in, run: gh auth login")
			os.Exit(1)
		}
	case len(args) >= 2 && args[0] == "pr" && args[1] == "list":
		search, head := flag(args, "--search"), flag(args, "--head")
		var out []pullRequest
		for _, pr := range load() {
			if search != "" && !strings.Contains(pr.Body, search) && !strings.Contains(pr.HeadRefName, search) {
				continue
			}
			if head != "" && pr.HeadRefName != head {
				continue
			}
			out = append(out, pr)
		}
		if out == nil {
			out = []pullRequest{}
		}
		_ = json.NewEncoder(os.Stdout).Encode(out)
	case len(args) >= 3 && args[0] == "pr" && args[1] == "view":
		n, _ := strconv.Atoi(args[2])
		for _, pr := range load() {
			if pr.Number == n {
				_ = json.NewEncoder(os.Stdout).Encode(pr)
				return
			}
		}
		fmt.Fprintf(os.Stderr, "no pull requests found for %s\n", args[2])
		os.Exit(1)
	default:
		fmt.Fprintf(os.Stderr, "fakegh: unexpected call: %q\n", args)
		os.Exit(2)
	}
}

// flag returns the value after name in args, or "".
func flag(args []string, name string) string {
	for i, a := range args {
		if a == name && i+1 < len(args) {
			return args[i+1]
		}
	}
	return ""
}

// load reads the pull requests of FAKEGH_PRS; none when it is not set.
func load() []pullRequest {
	path := os.Getenv("FAKEGH_PRS")
	if path == "" {
		return nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	var prs []pullRequest
	if err := json.Unmarshal(data, &prs); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	return prs
}
