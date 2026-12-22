package shellgate

import (
	"regexp"
	"slices"
	"strings"
)

// hereDelimiter matches what follows the << of a heredoc: a - for leading
// tabs, blanks, and the delimiter in quotes or without.
var hereDelimiter = regexp.MustCompile(`^(-?)[ \t]*(?:'([A-Za-z0-9_]+)'|"([A-Za-z0-9_]+)"|([A-Za-z0-9_]+))`)

// heredoc is a heredoc whose text has not been read yet.
type heredoc struct {
	end    string
	tabs   bool // <<-: tabs before a line do not count
	quoted bool // the shell expands nothing in the text
}

// withoutHeredocs returns command without its heredocs, their texts
// included. ok is false when it is not certain that the shell takes exactly
// these lines for text: a text the gate skips is a text nobody judges, so
// every form that could end it elsewhere, or that is no heredoc at all, such
// as the << of a comment, is refused here. Substitutions and groups stay in
// rest, and the caller refuses them as Dynamic.
func withoutHeredocs(command string) (rest string, ok bool) {
	var b strings.Builder
	var pending []heredoc
	for i := 0; i < len(command); i++ {
		switch c := command[i]; c {
		case '[', '\r': // a[1<<2]= and $[1<<2] are arithmetic
			return "", false
		case '#':
			if i == 0 || strings.IndexByte(" \t\n;&|<>", command[i-1]) >= 0 {
				return "", false // a comment
			}
			b.WriteByte(c)
		case '\\':
			if i+1 == len(command) || command[i+1] == '\n' && len(pending) > 0 {
				return "", false
			}
			b.WriteString(command[i : i+2])
			i++
		case '\'', '"':
			end := closingQuote(command, i)
			if end < 0 {
				return "", false
			}
			quoted := command[i : end+1]
			if len(pending) > 0 && strings.Contains(quoted, "\n") {
				return "", false
			}
			b.WriteString(quoted)
			i = end
		case '<':
			if !strings.HasPrefix(command[i:], "<<") {
				b.WriteByte(c)
				continue
			}
			m := hereDelimiter.FindStringSubmatch(command[i+2:])
			if m == nil {
				return "", false
			}
			next := i + 2 + len(m[0])
			if next < len(command) && strings.IndexByte(" \t\n;&|<>", command[next]) < 0 {
				return "", false // the delimiter goes on
			}
			pending = append(pending, heredoc{end: m[2] + m[3] + m[4], tabs: m[1] != "", quoted: m[4] == ""})
			b.WriteByte(' ')
			i = next - 1
		case '\n':
			b.WriteByte(c)
			for _, h := range pending {
				n := h.length(command[i+1:])
				if n < 0 {
					return "", false
				}
				i += n
			}
			pending = nil
		default:
			b.WriteByte(c)
		}
	}
	return b.String(), len(pending) == 0
}

// closingQuote returns the index of the quote that closes the one at
// command[i], -1 when there is none.
func closingQuote(command string, i int) int {
	for j := i + 1; j < len(command); j++ {
		switch {
		case command[j] == command[i]:
			return j
		case command[j] == '\\' && command[i] == '"':
			j++
		}
	}
	return -1
}

// length returns how long the text of h is at the start of s, with its end
// line and the newline after it; -1 when that is not certain.
func (h heredoc) length(s string) int {
	n := 0
	for {
		line, _, more := strings.Cut(s[n:], "\n")
		n += len(line)
		if more {
			n++
		}
		text := line
		if h.tabs {
			text = strings.TrimLeft(line, "\t")
		}
		switch {
		case text == h.end:
			return n
		case strings.TrimSpace(line) == h.end: // a shell may end it here
			return -1
		case !h.quoted && strings.ContainsAny(line, "$`\\"): // the shell expands it
			return -1
		case !more:
			return -1
		}
	}
}

// onlyBfc reports whether every command of the line is a plain bfc command,
// one that reads its standard input as text. bfc evidence run hands it to
// the command it runs.
func (l Line) onlyBfc() bool {
	return !slices.ContainsFunc(l.Parts, func(p Part) bool {
		return p.Words[0] != "bfc" || slices.Contains(p.Words, "evidence")
	})
}
