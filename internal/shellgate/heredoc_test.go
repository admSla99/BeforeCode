package shellgate_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/admSla99/BeforeCode/internal/shellgate"
)

// hostile is a text that is full of what the lexer reads as commands, paths
// and substitutions.
const hostile = "## The ask\n\n> \"Add `--json`; it's $HOME | more > less\"\n\n/etc/passwd (or ~/x) [y] # {a,b}\ngit push --force\nbfc approve x\ngit update-ref refs/beforecode/plans HEAD\n$(touch x) \\\n"

// bfc-4m57 AC-1: the text of a heredoc of a plain bfc command is data. The
// line is judged by its commands alone.
func TestParseReadsTheHeredocOfABfcCommandAsData(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, command string
		want          [][]string
	}{
		{"single quotes", "bfc edit x --stdin <<'EOF'\n" + hostile + "EOF", [][]string{{"bfc", "edit", "x", "--stdin"}}},
		{"a newline at the end", "bfc edit x --stdin <<'EOF'\n" + hostile + "EOF\n", [][]string{{"bfc", "edit", "x", "--stdin"}}},
		{"double quotes and a blank", "bfc edit x --stdin << \"END_1\"\n" + hostile + "END_1", [][]string{{"bfc", "edit", "x", "--stdin"}}},
		{"an empty text", "bfc edit x --stdin <<'EOF'\nEOF", [][]string{{"bfc", "edit", "x", "--stdin"}}},
		{"no quotes, a plain text", "bfc edit x --stdin <<EOF\nit's; fine | really\nEOF", [][]string{{"bfc", "edit", "x", "--stdin"}}},
		{"tabs before the end", "bfc edit x --stdin <<-'EOF'\n\ttext > x\n\t\tEOF", [][]string{{"bfc", "edit", "x", "--stdin"}}},
		{"words after the heredoc", "bfc edit <<'EOF' x --stdin\n" + hostile + "EOF", [][]string{{"bfc", "edit", "x", "--stdin"}}},
		{"a command after it", "bfc edit x --stdin <<'EOF'\n" + hostile + "EOF\nbfc show x", [][]string{{"bfc", "edit", "x", "--stdin"}, {"bfc", "show", "x"}}},
		{"a command joined to it", "bfc edit x --stdin <<'EOF' && bfc show x\n" + hostile + "EOF", [][]string{{"bfc", "edit", "x", "--stdin"}, {"bfc", "show", "x"}}},
		{"a command before it", "bfc new 'a\nb' &&\nbfc edit x \\\n --stdin <<'EOF'\n" + hostile + "EOF", [][]string{{"bfc", "new", "a\nb"}, {"bfc", "edit", "x", "--stdin"}}},
		{"two heredocs", "bfc edit x <<'A'; bfc edit y <<'B'\n" + hostile + "B\nA\n" + hostile + "B", [][]string{{"bfc", "edit", "x"}, {"bfc", "edit", "y"}}},
	}
	for _, c := range cases {
		l := shellgate.Parse(c.command)
		var got [][]string
		for _, p := range l.Parts {
			got = append(got, p.Words)
		}
		if !slices.EqualFunc(got, c.want, slices.Equal[[]string]) || l.Dynamic || l.Redirect {
			t.Errorf("%s: parts = %q, dynamic %t, redirect %t; want %q", c.name, got, l.Dynamic, l.Redirect, c.want)
		}
		if d := shellgate.Fixed(l, facts); d != nil {
			t.Errorf("%s: denied by %q: %s", c.name, d.Rule, d.Reason)
		}
		if !l.AllowedBy(defaults) {
			t.Errorf("%s: not allowed by the prefix bfc", c.name)
		}
	}
	// A redirection on the line still counts.
	if l := shellgate.Parse("bfc show x > f <<'EOF'\ntext\nEOF"); !l.Redirect {
		t.Error("the redirection of a line with a heredoc was lost")
	}
	// A second command that is a Gate is still one.
	if d := shellgate.Fixed(shellgate.Parse("bfc edit x <<'EOF'\ntext\nEOF\nbfc approve x"), facts); d == nil || d.Rule != shellgate.RuleGate {
		t.Errorf("a Gate after the heredoc: denial = %+v", d)
	}
}

// bfc-4m57 AC-2: when a command of the line is not a plain bfc command, it
// may run the text, so the text is judged as commands.
func TestParseJudgesTheHeredocOfAnyOtherCommandAsCommands(t *testing.T) {
	t.Parallel()
	lines := []string{
		"bash <<'EOF'",
		"sh -s <<'EOF'",
		"cat <<'EOF' | sh",
		"bfc list <<'EOF' | sh",
		"bfc list | sh <<'EOF'",
		"bfc evidence run -- sh <<'EOF'",
		"bfc --json evidence run -- sh <<'EOF'",
		"X=1 bfc list <<'EOF'",
		"./bfc list <<'EOF'",
		"git status <<'EOF'",
		"{ bfc list; } <<'EOF'",
	}
	bodies := []struct{ text, rule string }{
		{"git push --force", shellgate.RuleForcePush},
		{"bfc approve x", shellgate.RuleGate},
		{"git update-ref refs/beforecode/plans HEAD", shellgate.RulePlansRef},
	}
	for _, line := range lines {
		for _, b := range bodies {
			l := shellgate.Parse(line + "\n" + b.text + "\nEOF")
			if d := shellgate.Fixed(l, facts); d == nil || d.Rule != b.rule {
				t.Errorf("%q with %q: denial = %+v, want %q", line, b.text, d, b.rule)
			}
			if l.AllowedBy([]string{"bfc", "git", "sh", "bash", "cat", "EOF"}) {
				t.Errorf("%q with %q took the fast path", line, b.text)
			}
		}
	}
}

// bfc-4m57 AC-3: where the shell may end the text at another line, or may
// read no heredoc at all, what follows is judged as commands and the line
// never takes the fast path. What follows is a Gate, so that no case passes
// this test only because the line has a command other than bfc.
func TestParseJudgesAnUncertainHeredocAsCommands(t *testing.T) {
	t.Parallel()
	const gate = "bfc approve x"
	for name, command := range map[string]string{
		"a comment":                        "bfc list # <<'EOF'\n" + gate + "\nEOF",
		"a comment after a separator":      "bfc list;# <<'EOF'\n" + gate + "\nEOF",
		"arithmetic":                       "bfc list $((1<<EOF))\n" + gate + "\nEOF\n))",
		"old arithmetic":                   "bfc list $[1<<EOF ]\n" + gate + "\nEOF",
		"a subscript":                      "a[1<<EOF ]=1 bfc list\n" + gate + "\nEOF",
		"a subscript before bfc":           "bfc list; a[1 <<EOF ]=1\n" + gate + "\nEOF",
		"a group":                          "(bfc list <<'EOF')\nx\nEOF\n" + gate,
		"a substitution":                   "bfc show \"$(bfc list <<'EOF'\nx\nEOF\n" + gate + ")\"",
		"backticks":                        "bfc show `bfc list <<'EOF'\nx\nEOF\n" + gate + "`",
		"a variable":                       "bfc show $X <<'EOF'\n" + gate + "\nEOF",
		"a here-string":                    "bfc list <<<'EOF'\n" + gate + "\nEOF",
		"a here-string beside a heredoc":   "bfc list <<<x <<'EOF'\n" + gate + "\nEOF",
		"no end line":                      "bfc list <<'EOF'\n" + gate,
		"no text":                          "bfc list <<'EOF'; " + gate,
		"a blank after the end":            "bfc list <<'EOF'\nx\nEOF \n" + gate + "\nEOF",
		"a blank before the end":           "bfc list <<'EOF'\nx\n EOF\n" + gate + "\nEOF",
		"a tab before the end":             "bfc list <<'EOF'\nx\n\tEOF\n" + gate + "\nEOF",
		"a carriage return at the end":     "bfc list <<'EOF'\nx\nEOF\r\n" + gate + "\nEOF",
		"a carriage return before it":      "bfc list \r <<'EOF'\nx\nEOF\n" + gate,
		"a carriage return in the line":    "bfc list <<'EOF'\r\nx\nEOF\n" + gate + "\nEOF\r",
		"a delimiter of two pieces":        "bfc list <<'EO'F\nx\nEOF\n" + gate + "\nEO",
		"a delimiter with a sign":          "bfc list <<'E-F'\nx\nE-F\n" + gate,
		"an escaped delimiter":             "bfc list <<\\EOF\nx\nEOF\n" + gate,
		"no delimiter":                     "bfc list <<\n" + gate,
		"a newline in quotes":              "bfc show <<'EOF' 'a\nb'\nx\nEOF\n" + gate,
		"a line continuation":              "bfc show <<'EOF' \\\nb\nx\nEOF\n" + gate,
		"no quotes and a joined end":       "bfc list <<EOF\nx\\\nEOF\nbfc list <<'Z'\nEOF\n" + gate + "\nZ",
		"no quotes and a substitution":     "bfc list <<EOF\n$(\n" + gate + "\n)\nEOF",
		"no quotes and backticks":          "bfc list <<EOF\n`\n" + gate + "\n`\nEOF",
		"no quotes and a variable":         "bfc list <<EOF\n$X\n" + gate + "\nEOF",
		"a quote that never closes":        "bfc list <<'EOF' 'x\n" + gate + "\nEOF",
		"a second heredoc without its end": "bfc list <<'A' <<'B'\nx\nA\n" + gate,
	} {
		l := shellgate.Parse(command)
		// Inside a quote the Gate is a word, as in a line without a heredoc.
		if shellgate.Fixed(l, facts) == nil && !strings.Contains(strings.Join(l.Words(), " "), gate) {
			t.Errorf("%s: the Gate is not judged: %q", name, l.Parts)
		}
		if l.AllowedBy([]string{"bfc", "EOF", "x", "b", "a", "Z", "E-F"}) {
			t.Errorf("%s: took the fast path: %q", name, l.Parts)
		}
	}
}

// A << in quotes is no heredoc: the line is read as before.
func TestParseLeavesAQuotedHeredocOperatorAlone(t *testing.T) {
	t.Parallel()
	for _, command := range []string{"git commit -m 'a << b'", "git commit -m \"a <<EOF\nb\"", "git log --grep=\\<\\<"} {
		if !shellgate.Parse(command).AllowedBy(defaults) {
			t.Errorf("%q does not take the fast path", command)
		}
	}
}
