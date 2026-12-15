package tui

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"image/color"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"

	"github.com/admSla99/BeforeCode/internal/core"
)

// testTheme is the theme of the screen tests: dark, true color.
var testTheme = NewTheme(true, colorprofile.TrueColor)

// colorNames are the identifiers of Lip Gloss and x/ansi that name a color.
var colorNames = map[string]bool{
	"Color": true, "ANSIColor": true, "RGBColor": true, "NoColor": true,
	"BasicColor": true, "IndexedColor": true, "TrueColor": true,
	"Black": true, "Red": true, "Green": true, "Yellow": true, "Blue": true, "Magenta": true, "Cyan": true, "White": true,
	"BrightBlack": true, "BrightRed": true, "BrightGreen": true, "BrightYellow": true,
	"BrightBlue": true, "BrightMagenta": true, "BrightCyan": true, "BrightWhite": true,
	"RGBA": true, "NRGBA": true,
}

var hexColor = regexp.MustCompile(`#[0-9a-fA-F]{3}(?:[0-9a-fA-F]{3})?\b`)

// namedColors returns where the Go source src names a color: a color
// constant or type of Lip Gloss, x/ansi or image/color, or a hex value in a
// string.
func namedColors(t *testing.T, name, src string) []string {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, name, src, 0)
	if err != nil {
		t.Fatal(err)
	}
	var found []string
	ast.Inspect(f, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.SelectorExpr:
			pkg, ok := n.X.(*ast.Ident)
			if ok && (pkg.Name == "lipgloss" || pkg.Name == "ansi" || pkg.Name == "color") && colorNames[n.Sel.Name] {
				found = append(found, fmt.Sprintf("%s: %s.%s", fset.Position(n.Pos()), pkg.Name, n.Sel.Name))
			}
		case *ast.BasicLit:
			if n.Kind != token.STRING {
				break
			}
			if s, err := strconv.Unquote(n.Value); err == nil && hexColor.MatchString(s) {
				found = append(found, fmt.Sprintf("%s: %s", fset.Position(n.Pos()), n.Value))
			}
		}
		return true
	})
	return found
}

// AC-1: only theme.go names a color.
func TestOnlyThemeNamesColors(t *testing.T) {
	t.Parallel()
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	for _, name := range files {
		if name == "theme.go" || strings.HasSuffix(name, "_test.go") {
			continue
		}
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		checked++
		for _, where := range namedColors(t, name, string(src)) {
			t.Errorf("%s names a color; take it from the theme in theme.go", where)
		}
	}
	if checked < 5 {
		t.Fatalf("checked %d files, want the screens of internal/tui", checked)
	}
	if got := len(namedColors(t, "theme.go", mustRead(t, "theme.go"))); got == 0 {
		t.Error("theme.go names no color: the check finds nothing")
	}
}

// The check of AC-1 finds every way a file could name a color.
func TestNamedColorsFindsColors(t *testing.T) {
	t.Parallel()
	src := `package tui
var (
	a = lipgloss.NewStyle().Foreground(lipgloss.Yellow)
	b = lipgloss.Color("#f26a1b")
	c = lipgloss.Color("12")
	d = ansi.BrightRed
	e = "#fff"
	f = "pull request #12"
)`
	got := namedColors(t, "x.go", src)
	if len(got) != 6 {
		t.Errorf("found %d colors, want 6: %q", len(got), got)
	}
}

func mustRead(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func hexOf(c color.Color) string {
	if c == nil {
		return "none"
	}
	r, g, b, _ := c.RGBA()
	return fmt.Sprintf("#%02x%02x%02x", r>>8, g>>8, b>>8)
}

// AC-2: the logo's colors on a dark true color terminal.
func TestDarkThemeUsesTheLogo(t *testing.T) {
	t.Parallel()
	th := NewTheme(true, colorprofile.TrueColor)
	const navy, cyan, orange = "#000720", "#22e5f5", "#f26a1b"
	for _, c := range []struct {
		what string
		got  color.Color
		want string
	}{
		{"selected text", th.selected.GetForeground(), navy},
		{"selected background", th.selected.GetBackground(), cyan},
		{"in-review", th.state(core.StateInReview).GetForeground(), orange},
		{"warnings", th.warn.GetForeground(), orange},
		{"the things-need-you box", th.box.GetBorderTopForeground(), orange},
		{"approved", th.state(core.StateApproved).GetForeground(), cyan},
		{"in-progress", th.state(core.StateInProgress).GetForeground(), cyan},
	} {
		if got := hexOf(c.got); got != c.want {
			t.Errorf("%s = %s, want %s", c.what, got, c.want)
		}
	}
}

// luminance is the WCAG relative luminance of c.
func luminance(c color.Color) float64 {
	r, g, b, _ := c.RGBA()
	lin := func(v uint32) float64 {
		s := float64(v>>8) / 255
		if s <= 0.04045 {
			return s / 12.92
		}
		return math.Pow((s+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(r) + 0.7152*lin(g) + 0.0722*lin(b)
}

// contrast is the WCAG contrast ratio of two colors.
func contrast(a, b color.Color) float64 {
	la, lb := luminance(a), luminance(b)
	return (max(la, lb) + 0.05) / (min(la, lb) + 0.05)
}

// textColors are the foreground colors of a theme's roles that sit on the
// terminal's background, with the contrast each needs: 3:1 for dim text,
// 4.5:1 for the rest.
func textColors(th Theme) map[string]struct {
	c    color.Color
	need float64
} {
	out := map[string]struct {
		c    color.Color
		need float64
	}{}
	add := func(name string, s lipgloss.Style, need float64) {
		if c := s.GetForeground(); c != nil {
			if _, none := c.(lipgloss.NoColor); !none {
				out[name] = struct {
					c    color.Color
					need float64
				}{c, need}
			}
		}
	}
	for name, s := range map[string]lipgloss.Style{
		"title": th.title, "heading": th.heading, "error": th.err, "tab": th.tab, "warn": th.warn,
		"ok": th.ok, "accent": th.accent, "short": th.short, "help key": th.help.ShortKey,
	} {
		add(name, s, 4.5)
	}
	add("dim", th.dim, 3)
	add("help description", th.help.ShortDesc, 3)
	for _, st := range []core.State{core.StateDraft, core.StateInReview, core.StateApproved, core.StateInProgress, core.StateDone, core.StateClosed, core.StateInvalid} {
		add("state "+string(st), th.state(st), 4.5)
	}
	return out
}

// AC-3: the theme's text reaches WCAG AA contrast on the backgrounds it
// is meant for.
func TestThemeContrast(t *testing.T) {
	t.Parallel()
	white, black, navy := lipgloss.Color("#ffffff"), lipgloss.Color("#000000"), lipgloss.Color("#000720")
	for _, c := range []struct {
		name string
		th   Theme
		bgs  map[string]color.Color
	}{
		{"light", NewTheme(false, colorprofile.TrueColor), map[string]color.Color{"white": white}},
		{"dark", NewTheme(true, colorprofile.TrueColor), map[string]color.Color{"black": black, "navy": navy}},
	} {
		texts := textColors(c.th)
		if len(texts) < 10 {
			t.Fatalf("%s theme: %d text colors, want every role", c.name, len(texts))
		}
		for name, tc := range texts {
			for bgName, bg := range c.bgs {
				if r := contrast(tc.c, bg); r < tc.need {
					t.Errorf("%s theme: %s %s on %s: contrast %.2f, want at least %.1f", c.name, name, hexOf(tc.c), bgName, r, tc.need)
				}
			}
		}
		for name, s := range map[string]lipgloss.Style{"selected": c.th.selected, "you": c.th.you} {
			if r := contrast(s.GetForeground(), s.GetBackground()); r < 4.5 {
				t.Errorf("%s theme: %s %s on %s: contrast %.2f, want at least 4.5", c.name, name, hexOf(s.GetForeground()), hexOf(s.GetBackground()), r)
			}
		}
	}
}

// AC-5: with 16 and 256 colors the plan states stay distinct, and orange
// never becomes the error red.
func TestThemeFallbacks(t *testing.T) {
	t.Parallel()
	groups := [][]core.State{
		{core.StateDraft},
		{core.StateInReview},
		{core.StateApproved, core.StateInProgress},
		{core.StateDone, core.StateClosed},
		{core.StateInvalid},
	}
	for _, p := range []colorprofile.Profile{colorprofile.ANSI, colorprofile.ANSI256} {
		for _, dark := range []bool{true, false} {
			th := NewTheme(dark, p)
			name := fmt.Sprintf("%s dark=%v", p, dark)
			seen := map[color.Color]core.State{}
			for _, g := range groups {
				c := th.state(g[0]).GetForeground()
				if !isProfileColor(c, p) {
					t.Errorf("%s: %s is %T %v, not a color of the profile", name, g[0], c, c)
				}
				for _, s := range g[1:] {
					if other := th.state(s).GetForeground(); other != c {
						t.Errorf("%s: %s is %v, want %v as %s", name, s, other, c, g[0])
					}
				}
				if prev, ok := seen[c]; ok {
					t.Errorf("%s: %s and %s are both %v", name, prev, g[0], c)
				}
				seen[c] = g[0]
			}
			if orange, red := th.warn.GetForeground(), th.err.GetForeground(); orange == red {
				t.Errorf("%s: orange and the error red are both %v", name, red)
			}
			if orange, red := th.box.GetBorderTopForeground(), th.state(core.StateInvalid).GetForeground(); orange == red {
				t.Errorf("%s: the box's orange and the invalid red are both %v", name, red)
			}
		}
	}
}

// isProfileColor says whether c is an explicit color of profile p.
func isProfileColor(c color.Color, p colorprofile.Profile) bool {
	switch c.(type) {
	case ansi.BasicColor:
		return p == colorprofile.ANSI
	case ansi.IndexedColor:
		return p == colorprofile.ANSI256
	}
	return false
}

// Without colors, as under NO_COLOR, the theme writes no color codes.
func TestThemeWithoutColors(t *testing.T) {
	t.Parallel()
	th := NewTheme(true, colorprofile.Ascii)
	for name, s := range map[string]lipgloss.Style{
		"selected": th.selected, "warn": th.warn, "in-review": th.state(core.StateInReview), "dim": th.dim,
	} {
		if _, none := s.GetForeground().(lipgloss.NoColor); !none {
			t.Errorf("%s has foreground %v, want none", name, s.GetForeground())
		}
	}
	if !th.selected.GetReverse() || !th.you.GetReverse() {
		t.Error("without colors the selected row and \"you\" are not in reverse video")
	}
	if NewTheme(true, colorprofile.TrueColor).selected.GetReverse() {
		t.Error("with colors the selected row is in reverse video, want navy on cyan")
	}
}

var sgr = regexp.MustCompile(`\x1b\[([0-9;:]*)m`)

// colorCodes returns the SGR sequences of s that set a color.
func colorCodes(s string) []string {
	var found []string
	for _, m := range sgr.FindAllStringSubmatch(s, -1) {
		for _, p := range strings.FieldsFunc(m[1], func(r rune) bool { return r == ';' || r == ':' }) {
			n, _ := strconv.Atoi(p)
			if n == 38 || n == 48 || n == 58 || (n >= 30 && n <= 37) || (n >= 40 && n <= 47) || (n >= 90 && n <= 97) || (n >= 100 && n <= 107) {
				found = append(found, strconv.Quote(m[0]))
				break
			}
		}
	}
	return found
}

// planListView is the loaded plan list of team() at 80x24 in theme th.
func planListView(t *testing.T, th Theme) string {
	t.Helper()
	m := NewPlanList(team(), th)
	var model tea.Model = m
	model, _ = model.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	model, _ = model.Update(m.load())
	return model.View().Content
}

// AC-6: under NO_COLOR, whose profile has no colors, the TUI writes no
// color codes and the selected row is in reverse video.
func TestNoColorWritesNoColorCodes(t *testing.T) {
	t.Parallel()
	colored := planListView(t, NewTheme(true, colorprofile.TrueColor))
	if len(colorCodes(colored)) == 0 {
		t.Fatalf("the true color plan list has no color codes: the check finds nothing\n%q", colored)
	}
	plain := planListView(t, NewTheme(true, colorprofile.Ascii))
	if codes := colorCodes(plain); len(codes) > 0 {
		t.Errorf("without colors the plan list writes color codes %v", codes)
	}
	if !strings.Contains(plain, "\x1b[7m") {
		t.Errorf("without colors the selected row is not in reverse video:\n%q", plain)
	}
}

// AC-4: the theme is chosen before the program starts; a background
// reported later does not change it.
func TestAppKeepsItsTheme(t *testing.T) {
	t.Parallel()
	f := newFakeTeam()
	for _, dark := range []bool{true, false} {
		app := NewApp(f, f, AppOptions{Interval: time.Hour, Theme: NewTheme(dark, colorprofile.TrueColor)})
		other := lipgloss.Color("#ffffff")
		if !dark {
			other = lipgloss.Color("#000000")
		}
		model, _ := app.Update(tea.BackgroundColorMsg{Color: other})
		if got := model.(App).opts.Theme; got.Dark() != dark {
			t.Errorf("dark theme %v became %v after the terminal reported %s", dark, got.Dark(), hexOf(other))
		}
	}
	if !NewApp(f, f, AppOptions{Interval: time.Hour}).opts.Theme.Dark() {
		t.Error("without a theme the app is not dark")
	}
}

// fgCode is the SGR parameters that set h as the foreground in true color.
func fgCode(h shade) string {
	c := lipgloss.Color(h.hex)
	r, g, b, _ := c.RGBA()
	return fmt.Sprintf("38;2;%d;%d;%d", r>>8, g>>8, b>>8)
}

// AC-7: plan documents render headings in the palette's cyan and inline
// code in its orange, in the dark and the light theme.
func TestMarkdownUsesThePalette(t *testing.T) {
	t.Parallel()
	const doc = "## Context\n\nRun `bfc start` first.\n\n- one\n"
	for _, dark := range []bool{true, false} {
		th := NewTheme(dark, colorprofile.TrueColor)
		cyan, orange := paletteCyan.light, paletteOrange.light
		if dark {
			cyan, orange = paletteCyan.dark, paletteOrange.dark
		}
		out := renderMarkdown(doc, 80, th)
		for what, want := range map[string]struct{ code, text string }{
			"heading":     {fgCode(cyan), "Context"},
			"inline code": {fgCode(orange), "bfc start"},
			"list marker": {fgCode(cyan), "• "},
		} {
			if !styledWith(out, want.code, want.text) {
				t.Errorf("dark=%v: %s %q is not in %s:\n%q", dark, what, want.text, want.code, out)
			}
		}
	}
}

// styledWith says whether text follows an SGR sequence with code in s, with
// at most other SGR sequences between them.
func styledWith(s, code, text string) bool {
	re := regexp.MustCompile(`\x1b\[[0-9;]*` + regexp.QuoteMeta(code) + `[0-9;]*m(?:\x1b\[[0-9;]*m|[ #\x{00a0}])*` + regexp.QuoteMeta(text))
	return re.MatchString(s)
}
