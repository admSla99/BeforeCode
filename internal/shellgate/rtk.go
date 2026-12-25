package shellgate

import (
	"slices"
	"strings"
)

// rtk is a program that runs a command and shortens its output (ADR 0059). A
// hook of the developer may put it before the commands of a session, and an
// agent may write it itself, so what counts is the command behind it.

// rtkLines are the commands of rtk that give their arguments to a shell.
var rtkLines = []string{"run", "err", "test", "summary"}

// behindRtk returns what words run when they start rtk: the words of a
// command, a line for a shell, or both when rtk may read them either way. It
// returns words themselves when they do not start rtk or nothing stands behind
// it. A command that is rtk's own, such as rtk gain, comes back under its name.
func behindRtk(words []string) (command []string, line string) {
	if len(words) == 0 || commandName(words[0]) != "rtk" {
		return words, ""
	}
	rest := withoutOptions(words[1:])
	if len(rest) == 0 {
		return words, ""
	}
	args := withoutOptions(rest[1:])
	switch {
	case rest[0] == "read": // what rtk makes of cat, head and tail
		return append([]string{"head"}, rest[1:]...), ""
	case rest[0] == "proxy":
		switch len(args) {
		case 0:
			return words, ""
		case 1: // rtk splits it into words
			return nil, args[0]
		}
		return args, ""
	case slices.Contains(rtkLines, rest[0]):
		if text, ok := lineOption(rest[1:]); ok && rest[0] == "run" { // the others have no -c
			// The words stay beside it: one may be the file of a redirection.
			return words, text
		}
		switch len(args) {
		case 0:
			return words, ""
		case 1:
			return nil, args[0]
		}
		return args, strings.Join(args, " ")
	}
	return rest, ""
}

// withoutOptions returns words from the first one that is no option. The
// options of rtk that stand before a command take no value.
func withoutOptions(words []string) []string {
	for i, w := range words {
		if !strings.HasPrefix(w, "-") {
			return words[i:]
		}
	}
	return nil
}

// lineOption returns the value of -c or --command among the options that args
// start with.
func lineOption(args []string) (string, bool) {
	for i, a := range args {
		if !strings.HasPrefix(a, "-") || a == "--" {
			break
		}
		if a == "-c" || a == "--command" {
			return strings.Join(args[i+1:min(i+2, len(args))], ""), true
		}
		if v, ok := strings.CutPrefix(a, "--command="); ok {
			return v, true
		}
		if v, ok := strings.CutPrefix(a, "-c"); ok {
			return strings.TrimPrefix(v, "="), true
		}
	}
	return "", false
}

// BehindRtk returns the words of the command that p runs through rtk or rtk
// proxy, to be matched against a list of commands. It returns the words of p
// for everything that is not surely one plain command: another program with
// the name rtk, such as ./rtk, and what rtk gives to a shell.
func (p Part) BehindRtk() []string {
	words := p.Words
	for words[0] == "rtk" {
		command, line := behindRtk(words)
		if line != "" || len(command) == 0 || len(command) == len(words) {
			return p.Words
		}
		words = command
	}
	return words
}
