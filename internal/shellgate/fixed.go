package shellgate

import (
	"fmt"
	"slices"
	"strings"
)

// The rules of the fixed denials (ADR 0042, step 1), named in the message
// of a denial.
const (
	RuleForcePush     = "no force push"
	RuleDefaultBranch = "no push to the default branch"
	RulePlansRef      = "no write to refs/beforecode/ except through bfc"
	RuleGate          = "no Gate"
	RuleOutside       = "no path outside the worktree"
)

// Denial is a command that no model and no config can allow.
type Denial struct {
	Rule   string
	Reason string
}

// Facts are what the fixed denials need to know about the repository.
type Facts struct {
	// Default is the name of the default branch, such as "main".
	Default string
	// Current is the branch the session has checked out, "" when detached.
	Current string
	// Gates are the bfc commands that are for people.
	Gates []string
}

// Fixed returns the first fixed denial that the words of l reach, nil when
// there is none. The paths a command names are not judged here.
func Fixed(l Line, f Facts) *Denial {
	// git log only reads the ref that it names, but not one that it writes to.
	if slices.ContainsFunc(l.written, namesPlansRef) {
		return &Denial{RulePlansRef, "it writes to refs/beforecode/, which only bfc writes"}
	}
	for _, words := range l.Commands() {
		if d := fixedPart(words, f); d != nil {
			return d
		}
	}
	return nil
}

// MentionsPush reports whether the line runs git push, the one fixed denial
// that needs the default branch.
func (l Line) MentionsPush() bool {
	for _, words := range l.Commands() {
		if sub, _ := gitSubcommand(words); sub == "push" {
			return true
		}
	}
	return false
}

func fixedPart(words []string, f Facts) *Denial {
	if len(words) == 0 {
		return nil
	}
	if commandName(words[0]) == "bfc" {
		for _, w := range words[1:] {
			if strings.HasPrefix(w, "-") {
				continue
			}
			if slices.Contains(f.Gates, w) {
				return &Denial{RuleGate, fmt.Sprintf("bfc %s is a Gate, which is for people", w)}
			}
			break
		}
		return nil // refs/beforecode/ is bfc's to write
	}
	sub, args := gitSubcommand(words)
	if sub == "push" {
		if d := pushDenial(args, f); d != nil {
			return d
		}
	}
	if slices.ContainsFunc(words, namesPlansRef) && !readsRefs(sub) {
		return &Denial{RulePlansRef, "it names refs/beforecode/, which only bfc writes"}
	}
	return nil
}

func namesPlansRef(word string) bool {
	return strings.Contains(strings.ToLower(strings.ReplaceAll(word, `\`, "/")), "refs/beforecode")
}

// readsRefs lists the git commands that cannot change a ref.
func readsRefs(sub string) bool {
	return slices.Contains([]string{"show", "log", "diff", "cat-file", "rev-parse", "ls-tree", "show-ref",
		"for-each-ref", "rev-list", "merge-base", "ls-remote", "name-rev", "describe", "grep", "blame", "ls-files"}, sub)
}

// gitSubcommand returns the git command of words and its arguments, "" when
// words do not run git. Options before the command are skipped.
func gitSubcommand(words []string) (string, []string) {
	if commandName(words[0]) != "git" {
		return "", nil
	}
	for i := 1; i < len(words); i++ {
		w := words[i]
		switch {
		case !strings.HasPrefix(w, "-"):
			return w, words[i+1:]
		case slices.Contains([]string{"-C", "-c", "--git-dir", "--work-tree", "--namespace", "--super-prefix", "--config-env"}, w):
			i++
		}
	}
	return "", nil
}

// pushValueFlags are the options of git push that take the next word.
var pushValueFlags = []string{"-o", "--push-option", "--repo", "--receive-pack", "--exec"}

func pushDenial(args []string, f Facts) *Denial {
	var positional []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "-f", a == "--force", a == "--mirror", a == "--force-if-includes", strings.HasPrefix(a, "--force-with-lease"):
			return &Denial{RuleForcePush, "git push " + a + " rewrites what the remote has"}
		case strings.HasPrefix(a, "--"):
			if slices.Contains(pushValueFlags, a) {
				i++
			}
			if a == "--all" {
				return &Denial{RuleDefaultBranch, "git push --all pushes the default branch " + f.Default}
			}
		case a == "-o":
			i++
		case strings.HasPrefix(a, "-") && len(a) > 1:
			if strings.Contains(a, "f") {
				return &Denial{RuleForcePush, "git push " + a + " rewrites what the remote has"}
			}
		default:
			positional = append(positional, a)
		}
	}
	var specs []string
	if len(positional) > 1 {
		specs = positional[1:]
	}
	for _, s := range specs {
		if strings.HasPrefix(s, "+") {
			return &Denial{RuleForcePush, fmt.Sprintf("the refspec %s forces the update", s)}
		}
	}
	if len(specs) == 0 && f.Current != "" && f.Current == f.Default {
		return &Denial{RuleDefaultBranch, fmt.Sprintf("git push without a refspec pushes the checked-out branch, which is the default branch %s", f.Default)}
	}
	for _, s := range specs {
		dst := s
		if _, after, ok := strings.Cut(s, ":"); ok {
			dst = after
		}
		dst = strings.TrimPrefix(strings.TrimPrefix(dst, "refs/heads/"), "+")
		if dst == "HEAD" || dst == "@" {
			dst = f.Current
		}
		if dst != "" && dst == f.Default {
			return &Denial{RuleDefaultBranch, fmt.Sprintf("the refspec %s updates the default branch %s", s, f.Default)}
		}
	}
	return nil
}
