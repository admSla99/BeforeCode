// Package shellgate reads a shell command line the way the shell gate of
// ADR 0042 needs: it splits it into its parts, matches them against the
// prefixes of gate.allow and finds the fixed denials that need only the
// words of the command. It starts no process and reads no file; the paths a
// command names and everything that needs git are the caller's.
//
// The lexer is conservative: where it cannot tell what the shell would do
// (a substitution, a variable, a group), it says so with Dynamic and the
// command never takes the fast path of gate.allow.
package shellgate

import (
	"slices"
	"strings"
)

// Part is one simple command of a command line: the words between two
// separators, with quotes and escapes removed.
type Part struct{ Words []string }

// Line is a command line split at ;, &, &&, ||, | and newlines.
type Line struct {
	Parts []Part
	// Dynamic is set when a part's words depend on something the lexer does
	// not evaluate: $(...), backticks, ${...}, $NAME, process substitution,
	// a group in parentheses or a first word that is not literal.
	Dynamic bool
	// Redirect is set when the line redirects output to a file.
	Redirect bool
}

// Parse splits command. Single quotes keep everything literal; double
// quotes keep separators and redirections literal but not substitutions.
func Parse(command string) Line {
	var l Line
	var words []string
	var word []rune
	inWord := false
	flushWord := func() {
		if inWord {
			words = append(words, string(word))
		}
		word, inWord = nil, false
	}
	flushPart := func() {
		flushWord()
		if len(words) > 0 {
			l.Parts = append(l.Parts, Part{words})
		}
		words = nil
	}
	rs := []rune(command)
	for i := 0; i < len(rs); i++ {
		c := rs[i]
		switch {
		case c == '\\':
			if i+1 < len(rs) {
				i++
				if rs[i] == '\n' { // a line continuation joins the lines
					continue
				}
				word, inWord = append(word, rs[i]), true
			}
		case c == '\'':
			inWord = true
			for i++; i < len(rs) && rs[i] != '\''; i++ {
				word = append(word, rs[i])
			}
		case c == '"':
			inWord = true
			for i++; i < len(rs) && rs[i] != '"'; i++ {
				switch {
				case rs[i] == '\\' && i+1 < len(rs) && strings.ContainsRune("\"\\$`\n", rs[i+1]):
					i++
					if rs[i] != '\n' {
						word = append(word, rs[i])
					}
				case rs[i] == '`' || rs[i] == '$' && expands(rs, i):
					l.Dynamic = true
					word = append(word, rs[i])
				default:
					word = append(word, rs[i])
				}
			}
		case c == '`' || c == '$' && expands(rs, i):
			l.Dynamic = true
			word, inWord = append(word, c), true
		case c == '(' || c == ')':
			l.Dynamic = true
			flushPart()
		case c == ' ' || c == '\t' || c == '\r':
			flushWord()
		case c == '\n' || c == ';':
			flushPart()
		case c == '|':
			flushPart()
			if i+1 < len(rs) && (rs[i+1] == '|' || rs[i+1] == '&') {
				i++
			}
		case c == '&':
			switch {
			case i+1 < len(rs) && rs[i+1] == '&':
				i++
				flushPart()
			case i+1 < len(rs) && rs[i+1] == '>': // &> and &>>: both outputs to a file
				l.Redirect = true
				flushWord()
				i++
			default:
				flushPart()
			}
		case c == '>':
			if i+1 < len(rs) && rs[i+1] == '(' { // process substitution
				l.Dynamic = true
				continue
			}
			// >&2 and 2>&1 duplicate a descriptor; they write no file.
			if i+2 < len(rs) && rs[i+1] == '&' && (rs[i+2] >= '0' && rs[i+2] <= '9' || rs[i+2] == '-') {
				flushWord()
				i += 2
				continue
			}
			l.Redirect = true
			flushWord()
			for i+1 < len(rs) && (rs[i+1] == '>' || rs[i+1] == '|') {
				i++
			}
		case c == '<' && i+1 < len(rs) && rs[i+1] == '(':
			l.Dynamic = true
		default:
			word, inWord = append(word, c), true
		}
	}
	flushPart()
	for _, p := range l.Parts {
		// The command word must be what it says: no variable and no tilde.
		if first := p.Words[0]; strings.ContainsAny(first, "$`") {
			l.Dynamic = true
		}
		for _, w := range p.Words {
			// git diff --output=FILE writes a file like a redirection does.
			if w == "--output" || strings.HasPrefix(w, "--output=") {
				l.Redirect = true
			}
		}
	}
	return l
}

// expands reports whether the $ at rs[i] starts an expansion.
func expands(rs []rune, i int) bool {
	if i+1 >= len(rs) {
		return false
	}
	n := rs[i+1]
	return n == '(' || n == '{' || n == '_' || n >= 'a' && n <= 'z' || n >= 'A' && n <= 'Z' ||
		n >= '0' && n <= '9' || strings.ContainsRune("@*#?!$-", n)
}

// Effective returns the words that a part runs. A command wrapped as
//
//	bfc evidence run [--rejects] [--task T-n] -- <command>
//
// runs <command> (ADR 0039), and that is what the gate judges: with the
// prefix bfc in gate.allow the wrapper would let any command through. ok is
// false for a wrapper without a command after --, which bfc refuses to run.
func (p Part) Effective() (words []string, ok bool) {
	words = p.Words
	for len(words) >= 3 && words[0] == "bfc" && words[1] == "evidence" && words[2] == "run" {
		inner := false
		for i := 3; i < len(words) && !inner; i++ {
			switch w := words[i]; {
			case w == "--":
				words, inner = words[i+1:], true
				if len(words) == 0 {
					return p.Words, false
				}
			case w == "--rejects", strings.HasPrefix(w, "--task="), strings.HasPrefix(w, "--rejects="):
			case w == "--task":
				i++
			default:
				return p.Words, false
			}
		}
		if !inner {
			return p.Words, false
		}
	}
	return words, true
}

// AllowedBy reports whether every part of the line starts with one of the
// prefixes, which are matched word by word, and the line has nothing the
// prefixes cannot vouch for: no substitution and no output redirection. A
// wrapper of bfc evidence run counts as the command it runs.
func (l Line) AllowedBy(prefixes []string) bool {
	if l.Dynamic || l.Redirect {
		return false
	}
	for _, p := range l.Parts {
		words, ok := p.Effective()
		if !ok || !slices.ContainsFunc(prefixes, func(prefix string) bool {
			want := strings.Fields(prefix)
			return len(want) > 0 && len(words) >= len(want) && slices.Equal(words[:len(want)], want)
		}) {
			return false
		}
	}
	return true
}

// Words returns the words of every part, each part as it runs.
func (l Line) Words() []string {
	var all []string
	for _, p := range l.Parts {
		w, _ := p.Effective()
		all = append(all, w...)
	}
	return all
}
