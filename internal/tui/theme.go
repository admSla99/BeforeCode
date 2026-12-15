package tui

import (
	"fmt"
	"image/color"

	"charm.land/bubbles/v2/help"
	gansi "charm.land/glamour/v2/ansi"
	"charm.land/glamour/v2/styles"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"

	"github.com/admSla99/BeforeCode/internal/core"
)

// The palette is the only place in internal/tui that names a color; a test
// fails when another file does. It is derived from the logo
// (docs/assets/bfc-logo.png): cyan #22e5f5 and orange #f26a1b on deep navy
// #000720. The TUI keeps the terminal's own background, so every color has
// a shade for dark terminals, the logo's own, and a darker one for light
// terminals. Terminals with 256 or 16 colors get explicit fallbacks, chosen
// so that the plan states stay distinct and orange never falls to the ANSI
// color of the error red.

// shade is one color of the palette on one kind of terminal background: its
// true color value and its fallbacks for terminals with 256 and 16 colors.
type shade struct {
	hex     string
	ansi256 ansi.IndexedColor
	ansi16  ansi.BasicColor
}

// hue is a color of the palette with its shade for dark and for light
// terminals.
type hue struct{ dark, light shade }

var (
	// paletteCyan is the logo's cyan: accents, tabs, headings, selection
	// and the approved and in-progress states.
	paletteCyan = hue{
		dark:  shade{"#22e5f5", 45, ansi.BrightCyan},
		light: shade{"#007a87", 23, ansi.Cyan},
	}
	// paletteOrange is the logo's orange: attention, such as warnings, the
	// in-review state, the "things need you" box and "you".
	paletteOrange = hue{
		dark:  shade{"#f26a1b", 208, ansi.BrightYellow},
		light: shade{"#b84a00", 130, ansi.Yellow},
	}
	// paletteNavy is the logo's background: text on cyan and orange on dark
	// terminals.
	paletteNavy = hue{
		dark:  shade{"#000720", 17, ansi.Black},
		light: shade{"#000720", 17, ansi.Black},
	}
	// paletteWhite is text on cyan and orange on light terminals.
	paletteWhite = hue{
		dark:  shade{"#ffffff", 231, ansi.BrightWhite},
		light: shade{"#ffffff", 231, ansi.BrightWhite},
	}
	// paletteText is neutral text that needs a color of its own: the draft
	// state.
	paletteText = hue{
		dark:  shade{"#d8deeb", 253, ansi.White},
		light: shade{"#000720", 17, ansi.Black},
	}
	// paletteMuted is a muted blue-grey: dim text and the done and closed
	// states.
	paletteMuted = hue{
		dark:  shade{"#7381a3", 103, ansi.BrightBlack},
		light: shade{"#5a6782", 60, ansi.BrightBlack},
	}
	// paletteRed is errors and the invalid state, tuned to sit with the
	// logo's colors.
	paletteRed = hue{
		dark:  shade{"#ff5c6c", 203, ansi.BrightRed},
		light: shade{"#c4162a", 160, ansi.Red},
	}
	// paletteGreen is good news: answers, merged pull requests and a done
	// sync.
	paletteGreen = hue{
		dark:  shade{"#4be3a0", 79, ansi.BrightGreen},
		light: shade{"#0b7a4b", 29, ansi.Green},
	}
)

// Theme is the TUI's styles, one Lip Gloss style per role, built from the
// palette for a dark or a light terminal and its color profile. The app
// gets it from AppOptions and hands it to every screen.
type Theme struct {
	built   bool
	dark    bool
	profile colorprofile.Profile

	title    lipgloss.Style // titles: bold
	heading  lipgloss.Style // headings of screens and sections: bold cyan
	dim      lipgloss.Style // hints and secondary text
	selected lipgloss.Style // the selected row and the status bar
	err      lipgloss.Style
	tab      lipgloss.Style // the shown tab
	warn     lipgloss.Style
	ok       lipgloss.Style
	accent   lipgloss.Style
	short    lipgloss.Style // Short IDs
	you      lipgloss.Style // "you" as the holder of a Task
	box      lipgloss.Style // the Inbox's "things need you" box
	help     help.Styles
}

// NewTheme returns the theme for a terminal with a dark or a light
// background and the given color profile. With a profile that has no
// colors, such as under NO_COLOR, the styles keep only their attributes.
func NewTheme(dark bool, profile colorprofile.Profile) Theme {
	t := Theme{built: true, dark: dark, profile: profile}
	cyan, orange, muted := t.color(paletteCyan), t.color(paletteOrange), t.color(paletteMuted)
	onColor := t.color(paletteNavy)
	if !dark {
		onColor = t.color(paletteWhite)
	}
	t.title = lipgloss.NewStyle().Bold(true)
	t.heading = lipgloss.NewStyle().Bold(true).Foreground(cyan)
	t.dim = lipgloss.NewStyle().Foreground(muted)
	t.selected = lipgloss.NewStyle().Foreground(onColor).Background(cyan)
	t.err = lipgloss.NewStyle().Foreground(t.color(paletteRed))
	t.tab = lipgloss.NewStyle().Bold(true).Underline(true).Foreground(cyan)
	t.warn = lipgloss.NewStyle().Foreground(orange)
	t.ok = lipgloss.NewStyle().Foreground(t.color(paletteGreen))
	t.accent = lipgloss.NewStyle().Foreground(cyan)
	t.short = lipgloss.NewStyle().Foreground(cyan)
	t.you = lipgloss.NewStyle().Foreground(onColor).Background(orange)
	t.box = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(orange).Padding(0, 1)
	if !t.hasColors() {
		// Without colors the selected row and "you" keep reverse video, so
		// they stay visible.
		t.selected = lipgloss.NewStyle().Reverse(true)
		t.you = lipgloss.NewStyle().Reverse(true)
	}
	key := lipgloss.NewStyle().Foreground(cyan)
	t.help = help.Styles{
		ShortKey: key, ShortDesc: t.dim, ShortSeparator: t.dim, Ellipsis: t.dim,
		FullKey: key, FullDesc: t.dim, FullSeparator: t.dim,
	}
	return t
}

// Dark says whether the theme is the one for dark terminals.
func (t Theme) Dark() bool { return t.dark }

// hasColors says whether the theme's profile writes colors.
func (t Theme) hasColors() bool {
	switch t.profile {
	case colorprofile.ANSI, colorprofile.ANSI256, colorprofile.TrueColor:
		return true
	}
	return false
}

// orDefault returns t, or the dark true color theme when t was never built.
func (t Theme) orDefault() Theme {
	if t.built {
		return t
	}
	return NewTheme(true, colorprofile.TrueColor)
}

// color is the shade of h for the theme's background in its profile.
func (t Theme) color(h hue) color.Color {
	s := h.light
	if t.dark {
		s = h.dark
	}
	return lipgloss.Complete(t.profile)(s.ansi16, s.ansi256, lipgloss.Color(s.hex))
}

// stateHue is the color of a Plan state.
func stateHue(s core.State) hue {
	switch s {
	case core.StateInReview:
		return paletteOrange
	case core.StateApproved, core.StateInProgress:
		return paletteCyan
	case core.StateDone, core.StateClosed:
		return paletteMuted
	case core.StateInvalid:
		return paletteRed
	default:
		return paletteText
	}
}

// state colors a Plan state.
func (t Theme) state(s core.State) lipgloss.Style {
	return lipgloss.NewStyle().Foreground(t.color(stateHue(s)))
}

// newHelp returns a help line in the theme's colors.
func (t Theme) newHelp() help.Model {
	h := help.New()
	h.Styles = t.help
	return h
}

// colorCode is the shade of h for the theme's background in its profile,
// written as Glamour takes a color: "#rrggbb" or an ANSI index; nil without
// colors.
func (t Theme) colorCode(h hue) *string {
	s := h.light
	if t.dark {
		s = h.dark
	}
	var code string
	switch t.profile {
	case colorprofile.TrueColor:
		code = s.hex
	case colorprofile.ANSI256:
		code = fmt.Sprint(int(s.ansi256))
	case colorprofile.ANSI:
		code = fmt.Sprint(int(s.ansi16))
	default:
		return nil
	}
	return &code
}

// markdownStyle is the Glamour style of plan documents: Glamour's dark or
// light style with headings, links, inline code, code blocks, list markers
// and block quotes in the palette's colors.
func (t Theme) markdownStyle() gansi.StyleConfig {
	s := styles.LightStyleConfig
	onColor := t.colorCode(paletteWhite)
	if t.dark {
		s = styles.DarkStyleConfig
		onColor = t.colorCode(paletteNavy)
	}
	cyan, orange, muted := t.colorCode(paletteCyan), t.colorCode(paletteOrange), t.colorCode(paletteMuted)
	s.Heading.Color = cyan
	s.H1.Color, s.H1.BackgroundColor = onColor, cyan
	s.H6.Color = muted
	s.Link.Color = cyan
	s.LinkText.Color = cyan
	s.Code.Color = orange
	s.CodeBlock.Color = muted
	// Glamour writes a block prefix in the surrounding style and a prefix
	// in the element's own: the bullet moves to the prefix to take cyan.
	s.Item.BlockPrefix, s.Item.Prefix, s.Item.Color = "", s.Item.BlockPrefix, cyan
	s.BlockQuote.Color = muted
	s.HorizontalRule.Color = muted
	return s
}
