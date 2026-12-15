package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// The styles of all screens are the roles of the Theme in theme.go, so
// that screens look alike and the palette lives in one place; the helpers
// below shape text and name no color.

// truncate cuts a styled line to width cells, ending it with "…".
func truncate(s string, width int) string {
	if width <= 0 {
		return s
	}
	return ansi.Truncate(s, width, "…")
}

// wrap wraps text to w cells.
func wrap(text string, w int) []string {
	if strings.TrimSpace(text) == "" {
		return nil
	}
	return strings.Split(ansi.Wrap(strings.TrimSpace(text), max(w, 1), ""), "\n")
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

// plural is n with noun, which gets an s unless n is 1: "1 Question",
// "2 open Questions".
func plural(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", n, noun)
}

func tail(lines []string, n int) []string {
	if len(lines) > n {
		return lines[len(lines)-n:]
	}
	return lines
}

func pad(lines []string, n int) []string {
	for len(lines) < n {
		lines = append(lines, "")
	}
	if len(lines) > n {
		lines = lines[:n]
	}
	return lines
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}
