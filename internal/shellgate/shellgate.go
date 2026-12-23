// Package shellgate reads a shell command line the way the shell gate of
// ADR 0042 needs: it splits it into its parts and finds the fixed denials
// that need only the words of a command, and the commands of the table that
// only gate.allow permits. It starts no process and reads no file; the paths a
// command names and everything that needs git are the caller's.
//
// The lexer is conservative: where it cannot tell what the shell would do
// (a substitution, a variable, a group), it says so with Dynamic, and the
// First mate, which runs only plain commands of a list, cannot run the line
// unless its commands are all (ADR 0051).
package shellgate

import (
	"regexp"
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
	// a group in parentheses, a first word that is not literal, a comment,
	// which is no part of the line, a carriage return or a heredoc
	// whose text is not read as data.
	Dynamic bool
	// Redirect is set when the line redirects output to a file.
	Redirect bool
}

// Parse splits command. Single quotes keep everything literal; double
// quotes keep separators and redirections literal but not substitutions.
//
// The text of a heredoc is data, and no part of the line, only when every
// command is a plain bfc command and it is certain where the text ends.
// Otherwise its lines are read as commands, because a shell may run them.
func Parse(command string) Line {
	l, heredoc := parse(command)
	if !heredoc {
		return l
	}
	if rest, ok := withoutHeredocs(command); ok {
		if data, _ := parse(rest); !data.Dynamic && data.onlyBfc() {
			return data
		}
	}
	l.Dynamic = true
	return l
}

// parse splits command and reads the lines of a heredoc as commands.
// heredoc is set when the line has a << outside quotes.
func parse(command string) (l Line, heredoc bool) {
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
	// Git Bash drops a carriage return and other shells take it for a letter,
	// so what stands around one, such as \ and a quote, is not certain.
	l.Dynamic = strings.Contains(command, "\r")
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
		case c == '#' && !inWord && (i == 0 || strings.ContainsRune(" \t\n;&|", rs[i-1])):
			// The shell ends a comment at the newline, whatever quotes it
			// has, and runs the next line. Dynamic keeps it from the First
			// mate, whose commands need none.
			l.Dynamic = true
			for i+1 < len(rs) && rs[i+1] != '\n' {
				i++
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
		case c == '$' && i+1 < len(rs) && (rs[i+1] == '\'' || rs[i+1] == '"'):
			// $'...' (ANSI-C quoting) can spell any character, so the words
			// it makes cannot be trusted; the quotes still delimit them.
			l.Dynamic = true
		case c == '`' || c == '$' && expands(rs, i):
			l.Dynamic = true
			word, inWord = append(word, c), true
		case c == '{' && expandsBraces(rs, i):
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
			if n := descriptor(rs[i+1:]); n > 0 {
				flushWord()
				i += n
				continue
			}
			l.Redirect = true
			flushWord()
			for i+1 < len(rs) && (rs[i+1] == '>' || rs[i+1] == '|') {
				i++
			}
		case c == '<':
			// Input redirection: the file is a word of its own, so its path
			// is judged like any other.
			if i+1 < len(rs) && rs[i+1] == '(' {
				l.Dynamic = true
				continue
			}
			flushWord()
			for i+1 < len(rs) && rs[i+1] == '<' {
				heredoc = true
				i++
			}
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
	return l, heredoc
}

// duplicates matches a descriptor after a >, such as &2, &- or &2-, that ends
// there: >&2x writes the file 2x, and to bash a \r is a letter like the x.
var duplicates = regexp.MustCompile(`^&([0-9]+-?|-)(?:[ \t\n;&|<>()]|$)`)

// descriptor returns the length of the descriptor at the start of rs, which
// follows a >, and 0 when there is none.
func descriptor(rs []rune) int {
	m := duplicates.FindStringSubmatch(string(rs))
	if m == nil {
		return 0
	}
	return 1 + len(m[1])
}

// expandsBraces reports whether the { at rs[i] opens a brace expansion such
// as {a,b} or {1..3}: a } before any unquoted blank, with a comma or ..
// between. Quoted runs are skipped, as the shell expands {"a b",c}.
func expandsBraces(rs []rune, i int) bool {
	for j := i + 1; j < len(rs); j++ {
		switch rs[j] {
		case '\'', '"': // a quoted run may hold blanks and a }
			end := j + 1
			for end < len(rs) && rs[end] != rs[j] {
				if rs[j] == '"' && rs[end] == '\\' {
					end++
				}
				end++
			}
			j = end
		case '\\':
			j++
		case ' ', '\t', '\n', ';', '&', '|':
			return false
		case '}':
			body := string(rs[i+1 : j])
			return strings.Contains(body, ",") || strings.Contains(body, "..")
		}
	}
	return false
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

// effective returns the words that a part runs. A command wrapped as
//
//	bfc evidence run [--rejects] [--task T-n] -- <command>
//
// runs <command> (ADR 0039), and that is what the gate judges. bfc still
// runs one without the -- (its argument parser accepts it), so then the
// words from the first word that is not a flag come back.
func (p Part) effective() []string {
	words := p.Words
	for len(words) >= 3 && commandName(words[0]) == "bfc" && words[1] == "evidence" && words[2] == "run" {
		i := 3
		for i < len(words) && strings.HasPrefix(words[i], "-") && words[i] != "--" {
			if words[i] == "--task" {
				i++
			}
			i++
		}
		if i < len(words) && words[i] == "--" {
			i++
		}
		words = words[min(i, len(words)):]
	}
	return words
}

// Words returns the words of every command that the line runs, see Commands.
func (l Line) Words() []string {
	var all []string
	for _, c := range l.Commands() {
		all = append(all, c...)
	}
	return all
}

var assignment = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*=`)

// shells are the commands whose -c argument is a command line.
var shells = []string{"sh", "bash", "zsh", "dash", "ksh"}

// Commands returns the words of each command that the line runs, as the
// fixed denials and the path check must see them: a wrapper of bfc evidence
// run removed, leading NAME=value, env, command, exec, nohup, time and keywords
// removed, and the string of sh -c and the like read as a line of its own.
func (l Line) Commands() [][]string { return l.commands(0) }

func (l Line) commands(depth int) [][]string {
	var out [][]string
	for _, p := range l.Parts {
		words := p.Words
		for n := -1; n != len(words); { // one wrapper may stand in another
			n = len(words)
			words = stripPrefixes(Part{words}.effective())
		}
		if len(words) == 0 {
			continue
		}
		out = append(out, words)
		if depth < 3 && slices.Contains(shells, commandName(words[0])) {
			for i := 1; i+1 < len(words); i++ {
				if w := words[i]; strings.HasPrefix(w, "-") && !strings.HasPrefix(w, "--") && strings.HasSuffix(w, "c") {
					out = append(out, Parse(words[i+1]).commands(depth+1)...)
					break
				}
			}
		}
	}
	return out
}

// keywords are the words of the shell that stand before a command in a
// loop, a condition or a group.
var keywords = []string{"if", "then", "elif", "else", "while", "until", "do", "!", "{"}

// stripPrefixes removes what runs another command without being it.
func stripPrefixes(words []string) []string {
	for len(words) > 0 {
		switch w := words[0]; {
		case assignment.MatchString(w):
			words = words[1:]
		case slices.Contains(keywords, w), slices.Contains([]string{"command", "exec", "nohup", "time"}, commandName(w)):
			words = words[1:]
		case commandName(w) == "env":
			words = words[1:]
			for len(words) > 0 && (strings.HasPrefix(words[0], "-") || assignment.MatchString(words[0])) {
				skip := 1
				if words[0] == "-u" || words[0] == "-C" || words[0] == "-S" {
					skip = 2
				}
				words = words[min(skip, len(words)):]
			}
		default:
			return words
		}
	}
	return words
}

// commandName is the command of word without its directory and .exe, in
// lower case, as Windows finds a program in any case.
func commandName(word string) string {
	word = strings.ToLower(strings.ReplaceAll(word, `\`, "/"))
	if i := strings.LastIndex(word, "/"); i >= 0 {
		word = word[i+1:]
	}
	return strings.TrimSuffix(word, ".exe")
}
