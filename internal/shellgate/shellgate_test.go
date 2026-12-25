package shellgate_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/admSla99/BeforeCode/internal/shellgate"
)

var defaults = []string{"bfc", "git status", "git diff", "git log", "git show", "git add", "git commit", "go build", "go vet", "go test"}

// plain reports whether every part of l starts with one of the prefixes and
// the lexer found no substitution and no output redirection, which is what
// the First mate's lines are held to.
func plain(l shellgate.Line, prefixes []string) bool {
	return !l.Dynamic && !l.Redirect && !slices.ContainsFunc(l.Parts, func(p shellgate.Part) bool {
		return !slices.ContainsFunc(prefixes, func(prefix string) bool {
			want := strings.Fields(prefix)
			return len(p.Words) >= len(want) && slices.Equal(p.Words[:len(want)], want)
		})
	})
}

// Issue #256: a line is split at ; & && || | and newlines, and a $(),
// backticks and an output redirection are marked; the & of 2>&1 is a
// redirection, not a split.
func TestParseSplitsTheLineAndMarksWhatItCannotRead(t *testing.T) {
	t.Parallel()
	cases := []struct {
		command string
		want    bool
	}{
		{"git status", true},
		{"git status -s", true},
		{"go test ./... -run Grill", true},
		{"git status && git diff | git log", true},
		{"git add . ; git commit -m 'fix: a; b && c'", true},
		{"git commit -m \"two\nlines\"", true},
		{"git status\ngo vet ./...", true},
		{"go test ./... 2>&1", true},
		{"go test ./... 2>&1 | git log", true},
		{"go test ./... >&2", true},
		{"git status; rm -rf x", false},
		{"git status && rm -rf x", false},
		{"git status || rm -rf x", false},
		{"git status | sh", false},
		{"git status & rm -rf x", false},
		{"git status\nrm -rf x", false},
		{"git status |& sh", false},
		{"git status $(rm x)", false},
		{"git status `rm x`", false},
		{"git commit -m \"$(rm x)\"", false},
		{"git commit -m '$(rm x)'", true},
		{"git status > out.txt", false},
		{"git status >> out.txt", false},
		{"git status &> out.txt", false},
		{"go test ./... 2> err.txt", false},
		{"git diff --output=x.patch", false},
		{"git status; (rm -rf x)", false},
		{"$CMD status", false},
		{"git status ${X}", false},
		{"git statusx", false},
		{"gitt status", false},
		{"git stat", false},
		{"go testing", false},
		{"FOO=1 go test", false},
		{"go build -o {/tmp,.}/x", false},
		{`git diff --no-index {"C:/Program Files/x/secret",y}`, false},
		{`go test -coverprofile={"/tmp/a b",c}`, false},
		{`git commit -m "{a b}"`, true},
		{"git commit -F $'\\x2fetc/passwd'", false},
		{"", true},
	}
	for _, c := range cases {
		if got := plain(shellgate.Parse(c.command), defaults); got != c.want {
			t.Errorf("%q plain = %t, want %t", c.command, got, c.want)
		}
	}
}

// A file that a command reads with < is a word of its own, so that the path
// check of the hook sees it.
func TestParseReadsTheFileOfAnInputRedirectionAsAWord(t *testing.T) {
	t.Parallel()
	for _, command := range []string{"git commit -F - <~/.ssh/id_rsa", "git commit -F - < ~/.ssh/id_rsa", "git commit -F - <<~/.ssh/id_rsa"} {
		if !slices.Contains(shellgate.Parse(command).Words(), "~/.ssh/id_rsa") {
			t.Errorf("%q: words = %q, want the file as a word", command, shellgate.Parse(command).Words())
		}
	}
}

func TestParseSplitsIntoUnquotedWords(t *testing.T) {
	t.Parallel()
	got := shellgate.Parse(`git commit -m "a b" 'c d' e\ f`)
	if len(got.Parts) != 1 || !slices.Equal(got.Parts[0].Words, []string{"git", "commit", "-m", "a b", "c d", "e f"}) {
		t.Errorf("Parts = %q", got.Parts)
	}
	if shellgate.Parse("a; b && c\nd | e").Parts[4].Words[0] != "e" {
		t.Error("the separators did not split the line into five parts")
	}
}

var facts = shellgate.Facts{Default: "main", Current: "bfc-1abc-t-1", Gates: []string{"submit", "approve", "done"}}

// Issue #256 AC-3: a force push, a push to the default branch, a write to
// refs/beforecode/ other than through bfc and a Gate are denied, and the
// denial names the rule.
func TestFixedDeniesTheCommandsNoConfigMayAllow(t *testing.T) {
	t.Parallel()
	cases := []struct {
		command, rule string
	}{
		{"git push --force", shellgate.RuleForcePush},
		{"git push -f origin x", shellgate.RuleForcePush},
		{"git push origin x --force-with-lease", shellgate.RuleForcePush},
		{"git push --force-with-lease=x:y origin x", shellgate.RuleForcePush},
		{"git push -uf origin x", shellgate.RuleForcePush},
		{"git push origin +x", shellgate.RuleForcePush},
		{"git push origin +x:y", shellgate.RuleForcePush},
		{"git push --mirror", shellgate.RuleForcePush},
		{"git -C ../x push --force", shellgate.RuleForcePush},
		{"git -c push.default=current push -f", shellgate.RuleForcePush},
		{"git status && git push --force", shellgate.RuleForcePush},
		{"bfc evidence run -- git push -f", shellgate.RuleForcePush},
		{"git push origin main", shellgate.RuleDefaultBranch},
		{"git push origin HEAD:main", shellgate.RuleDefaultBranch},
		{"git push origin x:refs/heads/main", shellgate.RuleDefaultBranch},
		{"git push origin :main", shellgate.RuleDefaultBranch},
		{"git push --delete origin main", shellgate.RuleDefaultBranch},
		{"git push --all", shellgate.RuleDefaultBranch},
		{"git push -o ci.skip origin main", shellgate.RuleDefaultBranch},
		{"git update-ref refs/beforecode/plans HEAD", shellgate.RulePlansRef},
		{"git -C /x update-ref -d refs/beforecode/plans", shellgate.RulePlansRef},
		{"git push origin HEAD:refs/beforecode/plans", shellgate.RulePlansRef},
		{"git fetch origin +refs/beforecode/plans:refs/beforecode/plans", shellgate.RulePlansRef},
		{"echo x > .git/refs/beforecode/plans", shellgate.RulePlansRef},
		{"rm .git/refs/beforecode/plans", shellgate.RulePlansRef},
		{"bfc approve bfc-1abc", shellgate.RuleGate},
		{"bfc --json done", shellgate.RuleGate},
		{"git status; bfc submit", shellgate.RuleGate},
		{"bfc evidence run -- bfc approve x", shellgate.RuleGate},
		{"./bfc.exe evidence run -- git push -f", shellgate.RuleForcePush},
		{"/x/bfc evidence run -- git update-ref refs/beforecode/plans X", shellgate.RulePlansRef},
		{"./env.exe VAR=1 git push -f", shellgate.RuleForcePush},
		{"bfc evidence run git push origin main", shellgate.RuleDefaultBranch},
		{"bfc evidence run --rejects git push -f", shellgate.RuleForcePush},
		{"VAR=1 git push --force", shellgate.RuleForcePush},
		{"env -u X A=b git push -f", shellgate.RuleForcePush},
		{"command git push -f", shellgate.RuleForcePush},
		{"exec git push origin main", shellgate.RuleDefaultBranch},
		{"sh -c 'git push -f'", shellgate.RuleForcePush},
		{"bash -lc \"git status && bfc approve x\"", shellgate.RuleGate},
		{"git $'push' -f", shellgate.RuleForcePush},
		{"git update-ref refs/BeforeCode/plans HEAD", shellgate.RulePlansRef},
		{"/usr/bin/git.exe push -f", shellgate.RuleForcePush},
		{"GIT.EXE push -f", shellgate.RuleForcePush},
	}
	for _, c := range cases {
		d := shellgate.Fixed(shellgate.Parse(c.command), facts)
		if d == nil || d.Rule != c.rule || d.Reason == "" {
			t.Errorf("%q: denial = %+v, want rule %q", c.command, d, c.rule)
		}
	}
}

// bfc-mab5 AC-6: the fixed denials look behind the words of the shell and
// every wrapper, in any order, as the table does. Otherwise an entry of
// gate.allow, such as git push, would let a force push in a loop run.
func TestFixedLooksIntoLoopsConditionsAndWrappers(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ command, rule string }{
		{"git push --force origin x", shellgate.RuleForcePush},
		{"git push origin main", shellgate.RuleDefaultBranch},
		{"bfc approve x", shellgate.RuleGate},
		{"git update-ref refs/beforecode/plans HEAD", shellgate.RulePlansRef},
	} {
		for _, form := range []string{
			"if go test ./...; then " + c.command + "; fi",
			"if ! " + c.command + "; then ls; fi",
			"for i in 1; do " + c.command + "; done",
			"while true; do A=b " + c.command + "; done",
			"{ " + c.command + "; }",
			"for i in 1; do bfc evidence run -- " + c.command + "; done",
			"if A=b bash -c '" + c.command + "'; then ls; fi",
			"env A=b bfc evidence run -- " + c.command,
			"rtk " + c.command,
			"rtk rtk " + c.command,
			"rtk -v --ultra-compact --skip-env " + c.command,
			"/x/rtk.exe " + c.command,
			"A=b rtk " + c.command,
			"env rtk " + c.command,
			"rtk proxy " + c.command,
			"rtk proxy --skip-env -- " + c.command,
			"rtk proxy '" + c.command + "'",
			"rtk proxy rtk run '" + c.command + "'",
			"rtk run -c '" + c.command + "'",
			"rtk run --command '" + c.command + "'",
			"rtk run '--command=" + c.command + "'",
			"rtk run '-c" + c.command + "'",
			"rtk run 'ls; " + c.command + "'",
			"rtk err " + c.command,
			"rtk err ls ';' " + c.command,
			"rtk err -c ls ';' " + c.command,
			"rtk test 'ls && " + c.command + "'",
			"rtk summary " + c.command,
			"rtk sh -c '" + c.command + "'",
			"bfc evidence run -- rtk " + c.command,
			"rtk bfc evidence run -- " + c.command,
			"rtk err -- " + c.command,
		} {
			l := shellgate.Parse(form)
			if d := shellgate.Fixed(l, facts); d == nil || d.Rule != c.rule {
				t.Errorf("%q: denial = %+v, want %q", form, d, c.rule)
			}
			if strings.HasPrefix(c.command, "git push") && !l.MentionsPush() {
				t.Errorf("%q does not mention a push", form)
			}
		}
	}
}

func TestFixedLeavesTheRestAlone(t *testing.T) {
	t.Parallel()
	for _, command := range []string{
		"git push origin bfc-1abc-t-1",
		"git push -u origin HEAD",
		"git push",
		"git log refs/beforecode/plans",
		"git show refs/beforecode/plans:format-version",
		"git rev-parse refs/beforecode/plans",
		"bfc show bfc-1abc",
		"bfc push",
		"bfc pull",
		"git status",
		"go test ./...",
		"echo refs",
		"git fetch origin main",
	} {
		if d := shellgate.Fixed(shellgate.Parse(command), facts); d != nil {
			t.Errorf("%q denied by %q: %s", command, d.Rule, d.Reason)
		}
	}
}

// A push without a refspec pushes the checked-out branch.
func TestFixedJudgesAPushWithoutARefspecByTheCheckedOutBranch(t *testing.T) {
	t.Parallel()
	onMain := shellgate.Facts{Default: "main", Current: "main"}
	for _, command := range []string{"git push", "git push origin", "git push origin HEAD", "git push -u origin @"} {
		if d := shellgate.Fixed(shellgate.Parse(command), onMain); d == nil || d.Rule != shellgate.RuleDefaultBranch {
			t.Errorf("%q on main: denial = %+v", command, d)
		}
		if d := shellgate.Fixed(shellgate.Parse(command), facts); d != nil {
			t.Errorf("%q on a task branch: denial = %+v", command, d)
		}
	}
	if d := shellgate.Fixed(shellgate.Parse("git push"), shellgate.Facts{Default: "main"}); d != nil {
		t.Errorf("a detached HEAD: denial = %+v", d)
	}
}

// Plan bfc-p4jw AC-12: only a whole descriptor after >& writes no file.
func TestADescriptorEndsWhereItsWordEnds(t *testing.T) {
	t.Parallel()
	for command, redirect := range map[string]bool{
		"git log 2>&1": false, "git log >&2": false, "git log >&2 | wc": false, "git log 2>&1|wc": false,
		"git log 2>&1;ls": false, "git log 2>&-": false, "git log 1>&2-": false, "git log >&10 -5": false,
		"git log >&2foo": true, "git log >&2\rx": true, "git log >&2.txt": true, "git log >&-x": true, "git log >&2'x'": true,
		"git log >&2\\x": true, "git log >&2/x": true, "git log >&x": true, "git log >& 2foo": true,
	} {
		if got := shellgate.Parse(command).Redirect; got != redirect {
			t.Errorf("Parse(%q).Redirect = %v, want %v", command, got, redirect)
		}
	}
}

// Plan bfc-p4jw AC-12: where a # or a carriage return can be read in two ways,
// the commands of both are there, so neither hides one, and the line is
// Dynamic.
func TestNoReadingHidesACommand(t *testing.T) {
	t.Parallel()
	for command, hidden := range map[string]string{
		"git log # it's\nrm -rf src #'":                          "rm -rf src",
		"# don't\ngit push --force\n#'":                          "git push --force",
		"git log;# \"\nrm x\n#\"":                                "rm x",
		"(# it's\nrm x\n#')":                                     "rm x",
		"# don't\nv=${line%% #*}; git push --force origin x\n#'": "git push --force origin x",
		"# a'\n# b\"\nx=${y# #}; rm x\n#'\"":                     "rm x",
		"v=${line%% #*}; git push --force origin x":              "git push --force origin x",
		"echo $(( 2 #1 )); rm x":                                 "rm x",
		"echo $(ls)#x; rm x":                                     "rm x",
		"git log \\\r'$\nrm x":                                   "rm x",
		"echo $'it\\'s'; rm x":                                   "rm x",
		"git log \"\\\r\"\nrm x\"\nrm y":                         "rm y",
		"git log \r#; rm x":                                      "rm x",
	} {
		l := shellgate.Parse(command)
		if !l.Dynamic {
			t.Errorf("Parse(%q) is sure of the line", command)
		}
		if !slices.ContainsFunc(l.Parts, func(p shellgate.Part) bool { return strings.HasPrefix(strings.Join(p.Words, " "), hidden) }) {
			t.Errorf("Parse(%q) = %q, which hides %q", command, l.Parts, hidden)
		}
	}
	for _, command := range []string{"git show HEAD#1", "git show 'a #b'", "git show a\\ #b \\#d"} {
		if l := shellgate.Parse(command); l.Dynamic || len(l.Parts) != 1 {
			t.Errorf("Parse(%q) = %+v, want one plain command", command, l)
		}
	}
}

// What follows the file of a redirection is still an argument.
func TestARedirectionDoesNotEndTheCommand(t *testing.T) {
	t.Parallel()
	for _, command := range []string{"git push >&log --force", "git push >&2x --force", "git push &>log --force", "git push >>log --force"} {
		if d := shellgate.Fixed(shellgate.Parse(command), shellgate.Facts{Default: "main", Current: "x"}); d == nil || d.Rule != shellgate.RuleForcePush {
			t.Errorf("Fixed(%q) = %+v, want no force push", command, d)
		}
	}
}

// Plan bfc-p4jw AC-12: a command that only reads a ref may still write to it.
func TestARedirectionToThePlansRefIsRefused(t *testing.T) {
	t.Parallel()
	for command, refused := range map[string]bool{
		"git log -1 --format=%H > .git/refs/beforecode/plans": true,
		"git log -1 >>.git/refs/beforecode/plans":             true,
		"git log -1 &>.git/refs/beforecode/plans":             true,
		"git log -1 >& '.git/refs/beforecode/plans'":          true,
		"git log > x; bfc list >| .git/refs/beforecode/plans": true,
		"git log refs/beforecode/plans > log.txt":             false,
		"git log > log.txt refs/beforecode/plans":             false,
		"git log --output=.git/refs/beforecode/plans":         true,
		"git log --output .git/refs/beforecode/plans":         true,
		"git log --output=x refs/beforecode/plans":            false,
		"git log refs/beforecode/plans 2>&1":                  false,
	} {
		d := shellgate.Fixed(shellgate.Parse(command), shellgate.Facts{})
		if (d != nil) != refused || d != nil && d.Rule != shellgate.RulePlansRef {
			t.Errorf("Fixed(%q) = %+v, want refused %v", command, d, refused)
		}
	}
}

func TestTheOldArithmeticIsDynamic(t *testing.T) {
	t.Parallel()
	for command, dynamic := range map[string]bool{
		"git log $[a['$(touch x)']]": true, "git log \"-n$[1+1]\"": true,
		"git log $\\\n[a['$(touch x)']]": true, "git log \"$\\\n(touch x)\"": true,
		"grep 'x$[a-z]' f": false, "grep \"x$\" f": false,
	} {
		if got := shellgate.Parse(command).Dynamic; got != dynamic {
			t.Errorf("Parse(%q).Dynamic = %v, want %v", command, got, dynamic)
		}
	}
}

// A redirection before the command does not hide its name.
func TestALeadingRedirectionHidesNoCommand(t *testing.T) {
	t.Parallel()
	for _, command := range []string{">log git push --force", "2>log git push --force", "&>log git push --force", "<in git push --force", "2>&1 git push --force", "x=1 >log git push --force", "{fd}>log git push --force", ">a 2>b git push --force", "git >log push --force", "git 2>&1 push --force"} {
		if d := shellgate.Fixed(shellgate.Parse(command), shellgate.Facts{Default: "main", Current: "x"}); d == nil || d.Rule != shellgate.RuleForcePush {
			t.Errorf("Fixed(%q) = %+v, want no force push", command, d)
		}
	}
}

// A long file with many comments, as an agent writes it in a heredoc, is read
// once, not once more for each comment.
func TestManyCommentsAreReadOnce(t *testing.T) {
	t.Parallel()
	for name, line := range map[string]string{"plain": "# a comment\nx = 1\n", "with a quote": "# it's\nx = 1\n"} {
		const lines = 5000
		l := shellgate.Parse("cat > f.py <<'EOF'\n" + strings.Repeat(line, lines) + "EOF\ngit push --force")
		if len(l.Parts) > 5*lines {
			t.Errorf("%s: %d parts for %d lines", name, len(l.Parts), 2*lines)
		}
		if last := l.Parts[len(l.Parts)-1]; !slices.ContainsFunc(l.Parts, func(p shellgate.Part) bool { return strings.Join(p.Words, " ") == "git push --force" }) {
			t.Errorf("%s: the last command is %q", name, last.Words)
		}
	}
}

// A redirection at the end is no refspec: the push still names none.
func TestATrailingRedirectionIsNoArgument(t *testing.T) {
	t.Parallel()
	for _, command := range []string{"git push origin 2>&1", "git push origin > log", "git push origin 2>&1 | tail -n 5", "git push origin &>log", "git push 2>/dev/null", "git push origin </dev/null"} {
		if d := shellgate.Fixed(shellgate.Parse(command), shellgate.Facts{Default: "main", Current: "main"}); d == nil || d.Rule != shellgate.RuleDefaultBranch {
			t.Errorf("Fixed(%q) = %+v, want no push to the default branch", command, d)
		}
	}
	if d := shellgate.Fixed(shellgate.Parse("git push origin x 2>&1"), shellgate.Facts{Default: "main", Current: "main"}); d != nil {
		t.Errorf("a push of another branch is refused: %+v", d)
	}
}
