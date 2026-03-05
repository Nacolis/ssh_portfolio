package theme

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// ─── Color palette (renderer-independent) ──────────────────────────────────

var (
	Violet    = lipgloss.Color("#BF40BF")
	Green     = lipgloss.Color("#39FF14")
	Pink      = lipgloss.Color("#FF6EC7")
	DarkGray  = lipgloss.Color("#1A1A2E")
	MidGray   = lipgloss.Color("#3C3C5A")
	LightGray = lipgloss.Color("#8888AA")
	White     = lipgloss.Color("#E0E0FF")
	Cyan      = lipgloss.Color("#00D4FF")
	Red       = lipgloss.Color("#FF3366")
)

// ─── Theme ──────────────────────────────────────────────────────────────────

// Theme holds all lipgloss styles bound to a specific renderer.
// Create one per SSH session via New(bubbletea.MakeRenderer(sess)) so that
// each client's color capabilities are respected instead of using the
// process-level default renderer (which has no TTY in Docker).
type Theme struct {
	Renderer *lipgloss.Renderer

	Title          lipgloss.Style
	Subtitle       lipgloss.Style
	Accent         lipgloss.Style
	Muted          lipgloss.Style
	Label          lipgloss.Style
	Value          lipgloss.Style
	Tag            lipgloss.Style
	SectionBox     lipgloss.Style
	ActiveTab      lipgloss.Style
	InactiveTab    lipgloss.Style
	SelectedItem   lipgloss.Style
	UnselectedItem lipgloss.Style
	TypeBadge      lipgloss.Style
	Cursor         lipgloss.Style
	DetailBox      lipgloss.Style
	ASCIIArt       lipgloss.Style
	StatusBar      lipgloss.Style
	URL            lipgloss.Style
}

// New builds a Theme whose every style is attached to r.
func New(r *lipgloss.Renderer) Theme {
	return Theme{
		Renderer: r,

		Title: r.NewStyle().
			Bold(true).
			Foreground(Green).
			BorderStyle(lipgloss.DoubleBorder()).
			BorderForeground(Violet).
			Padding(0, 2),

		Subtitle: r.NewStyle().
			Bold(true).
			Foreground(Pink).
			MarginTop(1).
			MarginBottom(1),

		Accent: r.NewStyle().
			Foreground(Green).
			Bold(true),

		Muted: r.NewStyle().
			Foreground(LightGray),

		Label: r.NewStyle().
			Foreground(Violet).
			Bold(true).
			Width(14),

		Value: r.NewStyle().
			Foreground(White),

		Tag: r.NewStyle().
			Foreground(lipgloss.Color("#000000")).
			Background(Green).
			Padding(0, 1).
			Bold(true),

		SectionBox: r.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(MidGray).
			Padding(1, 2).
			MarginBottom(1),

		ActiveTab: r.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#000000")).
			Background(Green).
			Padding(0, 2),

		InactiveTab: r.NewStyle().
			Foreground(LightGray).
			Padding(0, 2),

		SelectedItem: r.NewStyle().
			Foreground(Green).
			Bold(true).
			Underline(true).
			PaddingLeft(1),

		UnselectedItem: r.NewStyle().
			Foreground(LightGray).
			Bold(true).
			PaddingLeft(3),

		TypeBadge: r.NewStyle().
			Foreground(MidGray).
			Padding(0, 1),

		Cursor: r.NewStyle().
			Foreground(Pink).
			Bold(true),

		DetailBox: r.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(Violet).
			Padding(1, 2).
			MarginBottom(1),

		ASCIIArt: r.NewStyle().
			Foreground(Cyan).
			Bold(true),

		StatusBar: r.NewStyle().
			Foreground(LightGray).
			MarginTop(1),

		URL: r.NewStyle().
			Foreground(Cyan).
			Underline(true),
	}
}

// Separator renders a horizontal rule of the given width.
func (t Theme) Separator(width int) string {
	return t.Renderer.NewStyle().
		Foreground(MidGray).
		Render(strings.Repeat("─", width))
}
