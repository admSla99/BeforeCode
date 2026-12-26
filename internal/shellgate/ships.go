package shellgate

import (
	"fmt"
	"slices"
	"strings"
)

// RuleNothingShips is the rule of a session whose worktree is a laboratory: a
// Crewmate for a question (ADR 0060). No config can lift it.
const RuleNothingShips = "nothing leaves a question"

// Ships returns the first command of l that would take something out of the
// worktree of a question or change what the clone shares: a commit, a push, a
// branch, gh except to read, what publishes, and bfc but for bfcReads, the
// commands of bfc that only read, each as its words. nil when there is none.
func Ships(l Line, bfcReads []string) *Denial {
	for _, words := range l.Commands() {
		if why := ships(words, bfcReads); why != "" {
			return &Denial{RuleNothingShips, why}
		}
	}
	return nil
}

// publishers are the programs that publish, each with the commands that do.
var publishers = map[string][]string{
	"npm": {"publish"}, "pnpm": {"publish"}, "yarn": {"publish"}, "bun": {"publish"}, "cargo": {"publish"},
	"poetry": {"publish"}, "uv": {"publish"}, "vsce": {"publish"}, "ovsx": {"publish"}, "lerna": {"publish"},
	"docker": {"push"}, "podman": {"push"}, "helm": {"push"}, "gem": {"push"}, "twine": {"upload"},
	"mvn": {"deploy"}, "goreleaser": {"release"}, "electron-builder": {"publish"},
}

func ships(words, bfcReads []string) string {
	name, args := commandName(words[0]), words[1:]
	switch name {
	case "git":
		return gitShips(words)
	case "gh":
		if plain := plainWords(args, "-R", "--repo"); !ghReads(args, plain) {
			return "gh only shows things here, such as gh pr view"
		}
	case "bfc":
		if !readsWithBfc(args, bfcReads) {
			return "of bfc only these run here: " + strings.Join(bfcReads, ", ")
		}
	}
	if name == "npm" { // its options with a value, as in the table
		args = plainWords(args, "--prefix", "-w", "--workspace")
	}
	if slices.ContainsFunc(plainWords(args), func(w string) bool { return slices.Contains(publishers[name], w) }) {
		return fmt.Sprintf("`%s` publishes", strings.Join(words[:min(3, len(words))], " "))
	}
	return ""
}

// gitShips says what a git command would write beside the worktree. HEAD stays
// detached, so that a merge or a reset there moves no branch.
func gitShips(words []string) string {
	sub, args := gitSubcommand(words)
	flag := func(names ...string) bool {
		return slices.ContainsFunc(args, func(a string) bool { return slices.Contains(names, a) })
	}
	reads := false
	switch sub {
	case "commit", "commit-tree":
		return "git " + sub + " commits, and nothing is committed here"
	case "push", "send-pack", "send-email":
		return "git " + sub + " sends, and nothing is sent from here"
	case "update-ref", "symbolic-ref", "fast-import", "filter-branch", "replace", "rebase":
	case "checkout":
		reads = flag("--detach") || restoresFiles(args)
	case "switch":
		reads = flag("--detach", "-d")
	case "branch":
		reads = branchReads(args)
	case "tag":
		reads = len(args) == 0 || flag("-l", "--list", "--contains", "--points-at", "--merged")
	case "stash", "notes":
		reads = len(args) > 0 && slices.Contains([]string{"list", "show"}, args[0])
	case "worktree":
		reads = len(args) > 0 && args[0] == "list"
	case "remote":
		plain := plainWords(args)
		reads = len(plain) == 0 || plain[0] == "show" || plain[0] == "get-url"
	case "config":
		reads = flag("-l", "--list", "list", "get") || slices.ContainsFunc(args, func(a string) bool { return strings.HasPrefix(a, "--get") }) || len(plainWords(args, "-f", "--file")) == 1
	case "fetch", "pull": // origin main:copy makes the branch copy
		reads = !slices.ContainsFunc(plainWords(args), func(w string) bool {
			return strings.Contains(w, ":") && !strings.Contains(w, "://") && !strings.Contains(w, "@")
		})
	default:
		reads = true
	}
	switch {
	case reads:
		return ""
	case sub == "checkout" || sub == "switch":
		return "git " + sub + " could work on a branch of the clone; use git switch --detach <commit>, or git checkout <commit> -- <file>"
	}
	return "git " + sub + " changes what the clone shares with the developer"
}

// restoresFiles says that git checkout with args takes files after --, and
// neither makes a branch nor goes to one, as `git checkout main --` does.
func restoresFiles(args []string) bool {
	end := slices.Index(args, "--")
	return end >= 0 && end < len(args)-1 && !slices.ContainsFunc(args[:end], func(a string) bool {
		return strings.HasPrefix(a, "-b") || strings.HasPrefix(a, "-B") || strings.HasPrefix(a, "--orphan")
	})
}

func readsWithBfc(args, reads []string) bool {
	plain := plainWords(args)
	switch {
	case len(args) == 0, len(args) == len(plain)+1 && slices.Contains([]string{"--help", "-h", "--version", "-v"}, args[len(args)-1]):
		return true
	}
	return slices.ContainsFunc(reads, func(r string) bool { return startsWith(plain, strings.Fields(r)) })
}
