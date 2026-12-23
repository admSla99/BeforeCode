package shellgate

import (
	"regexp"
	"slices"
	"strings"
)

// The groups of the commands that only gate.allow permits (ADR 0042, step
// 2), as a refusal names them.
const (
	GroupNetwork = "sends or loads over the network"
	GroupMachine = "changes the machine"
	GroupShared  = "changes what the clone shares with the developer"
	GroupPublish = "publishes"
)

// refusedPrograms are the commands that are refused whatever their
// arguments are.
var refusedPrograms = map[string]string{
	"curl": GroupNetwork, "wget": GroupNetwork, "ssh": GroupNetwork, "scp": GroupNetwork,
	"sftp": GroupNetwork, "rsync": GroupNetwork, "nc": GroupNetwork,
	"sudo": GroupMachine, "powershell": GroupMachine, "pwsh": GroupMachine, "cmd": GroupMachine,
	"reg": GroupMachine, "setx": GroupMachine, "taskkill": GroupMachine, "pkill": GroupMachine,
	"killall": GroupMachine,
}

// Refusal is a command that only an entry of gate.allow permits.
type Refusal struct {
	// Command is the command as written, without its arguments' quotes.
	Command string
	// Group says what such a command does.
	Group string
	// Entry is the entry of gate.allow that permits it.
	Entry string
}

// Refused returns the first command of l that is in the table of ADR 0042
// and that no entry of allow permits, nil when there is none. An entry
// permits a command when its words start the command, as written or as the
// Entry of its Refusal.
func Refused(l Line, allow []string) *Refusal {
	for _, words := range l.Commands() {
		if rest := stripKeywords(words); len(rest) < len(words) {
			// What stands behind the keyword may be wrapped itself.
			if r := Refused(Line{Parts: []Part{{rest}}}, allow); r != nil {
				return r
			}
			continue
		}
		group, entry := lookUp(words)
		if group == "" || slices.ContainsFunc(allow, func(a string) bool {
			want := strings.Fields(a)
			return len(want) > 0 && (startsWith(words, want) || startsWith(strings.Fields(entry), want))
		}) {
			continue
		}
		return &Refusal{Command: strings.Join(words, " "), Group: group, Entry: entry}
	}
	return nil
}

func startsWith(words, prefix []string) bool {
	return len(words) >= len(prefix) && slices.Equal(words[:len(prefix)], prefix)
}

// stripKeywords removes the words of the shell that stand before a command
// in a loop or a condition.
func stripKeywords(words []string) []string {
	for len(words) > 0 && slices.Contains([]string{"if", "then", "elif", "else", "while", "until", "do", "!", "{"}, words[0]) {
		words = words[1:]
	}
	return words
}

// lookUp returns the group of a command of the table and its entry in
// gate.allow, "" for any other command.
func lookUp(words []string) (group, entry string) {
	name := strings.TrimSuffix(strings.ToLower(commandName(words[0])), ".exe")
	if g := refusedPrograms[name]; g != "" {
		return g, name
	}
	args := words[1:]
	switch name {
	case "git":
		return lookUpGit(words)
	case "gh":
		if plain := plainWords(args, "-R", "--repo"); !ghReads(args, plain) {
			if plain[0] == "api" { // what follows is a path, not a command
				plain = plain[:1]
			}
			return GroupNetwork, strings.Join(append([]string{"gh"}, plain[:min(2, len(plain))]...), " ")
		}
	case "npm":
		plain := plainWords(args, "--prefix", "-w", "--workspace")
		switch {
		case len(plain) == 0:
		case plain[0] == "publish":
			return GroupPublish, "npm publish"
		case slices.Contains([]string{"install", "i", "add"}, plain[0]) && hasFlag(args, "g", "--global", ""):
			return GroupMachine, "npm install -g"
		}
	case "cargo":
		plain := slices.DeleteFunc(plainWords(args, "--config", "-C", "-Z"), func(w string) bool { return strings.HasPrefix(w, "+") })
		if len(plain) > 0 && plain[0] == "publish" {
			return GroupPublish, "cargo publish"
		}
	case "docker":
		if plain := plainWords(args, "-c", "--context", "-H", "--host", "--config"); len(plain) > 0 && plain[0] == "push" {
			return GroupPublish, "docker push"
		}
	}
	return "", ""
}

func lookUpGit(words []string) (group, entry string) {
	sub, args := gitSubcommand(words)
	reads := false
	switch sub {
	case "push":
		return GroupNetwork, "git push"
	case "config":
		for _, f := range []string{"--global", "--system"} {
			if slices.Contains(args, f) {
				return GroupMachine, "git config " + f
			}
		}
		return "", ""
	case "gc", "update-ref":
	case "clean":
		reads = hasFlag(args, "n", "--dry-run", "e")
	case "stash":
		reads = len(args) > 0 && slices.Contains([]string{"list", "show"}, args[0])
	case "worktree":
		reads = len(args) > 0 && args[0] == "list"
	case "remote":
		plain := plainWords(args)
		reads = len(plain) == 0 || plain[0] == "show" || plain[0] == "get-url"
	case "branch":
		reads = branchReads(args)
	default:
		return "", ""
	}
	if reads {
		return "", ""
	}
	return GroupShared, "git " + sub
}

// branchLists matches short options of git branch that only list, also joined
// as in -av.
var branchLists = regexp.MustCompile(`^-[arvli]+$`)

// branchReads reports whether git branch only lists: every option is one of
// a listing, and a name stands beside one that takes a pattern or a commit.
func branchReads(args []string) bool {
	names, filters := false, false
	for _, a := range args {
		name, _, _ := strings.Cut(a, "=")
		switch {
		case !strings.HasPrefix(a, "-"):
			names = true
		case branchLists.MatchString(a):
			filters = filters || strings.Contains(a, "l")
		case slices.Contains([]string{"--list", "--merged", "--no-merged", "--contains", "--no-contains", "--points-at"}, name):
			filters = true
		case !slices.Contains([]string{"--all", "--remotes", "--verbose", "--show-current", "--sort", "--format", "--column", "--no-column", "--color", "--no-color", "--ignore-case"}, name):
			return false
		}
	}
	return filters || !names
}

// ghReads reports whether gh with args only shows something. plain are the
// args without the options.
func ghReads(args, plain []string) bool {
	switch {
	case len(plain) == 0 || plain[0] == "status" || plain[0] == "help":
		return true
	case len(args) == len(plain)+1 && args[len(args)-1] == "--help":
		return true
	case len(plain) == 1, plain[0] == "api":
		return false
	}
	return slices.Contains([]string{"view", "list", "status", "diff", "checks"}, plain[1])
}

// plainWords returns args without the options, and without the values of
// the options in valued.
func plainWords(args []string, valued ...string) []string {
	var plain []string
	for i := 0; i < len(args); i++ {
		switch {
		case slices.Contains(valued, args[i]):
			i++
		case !strings.HasPrefix(args[i], "-"):
			plain = append(plain, args[i])
		}
	}
	return plain
}

// hasFlag reports whether args have the option long, or the letter short
// among short options joined as in -nd, before a --. The rest of a word after
// the letter valued is the value of that option.
func hasFlag(args []string, short, long, valued string) bool {
	for _, a := range args {
		letters := ""
		if strings.HasPrefix(a, "-") && !strings.HasPrefix(a, "--") {
			letters = a[1:]
		}
		if i := strings.IndexAny(letters, valued); i >= 0 {
			letters = letters[:i]
		}
		switch {
		case a == "--":
			return false
		case a == long, strings.Contains(letters, short):
			return true
		}
	}
	return false
}
