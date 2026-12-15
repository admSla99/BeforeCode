package main

import (
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/charmbracelet/colorprofile"
)

// AC-4: the theme follows the background the terminal reports, and is
// dark when it reports none.
func TestTUIThemeFollowsTheBackground(t *testing.T) {
	t.Parallel()
	env := []string{"TTY_FORCE=1", "TERM=xterm-256color", "COLORTERM=truecolor"}
	for _, dark := range []bool{true, false} {
		asked := 0
		th, profile := tuiTheme(env, io.Discard, func() bool { asked++; return dark })
		if th.Dark() != dark {
			t.Errorf("terminal reports dark=%v: the theme is dark=%v", dark, th.Dark())
		}
		if asked != 1 {
			t.Errorf("the background was asked %d times, want once before the start", asked)
		}
		if profile != colorprofile.TrueColor {
			t.Errorf("profile = %v, want TrueColor", profile)
		}
	}
}

// A terminal that cannot be asked, here a file in place of the terminal,
// is dark.
func TestDarkBackgroundWithoutATerminal(t *testing.T) {
	t.Parallel()
	f, err := os.Create(filepath.Join(t.TempDir(), "out"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = f.Close() })
	if !darkBackground(f, f) || !darkBackground(nil, nil) {
		t.Error("without a terminal the background is not dark")
	}
}

// AC-6: NO_COLOR turns the colors off in the theme and in the program's
// profile; the fallbacks follow the terminal's profile.
func TestTUIThemeProfile(t *testing.T) {
	t.Parallel()
	dark := func() bool { return true }
	for _, c := range []struct {
		env  []string
		want colorprofile.Profile
	}{
		{[]string{"TTY_FORCE=1", "TERM=xterm-256color", "NO_COLOR=1"}, colorprofile.ASCII},
		{[]string{"TTY_FORCE=1", "TERM=xterm-256color"}, colorprofile.ANSI256},
		{[]string{"TTY_FORCE=1", "TERM=xterm-256color", "COLORTERM=truecolor"}, colorprofile.TrueColor},
	} {
		if _, got := tuiTheme(c.env, io.Discard, dark); got != c.want {
			t.Errorf("%v: profile %v, want %v", c.env, got, c.want)
		}
	}
}
