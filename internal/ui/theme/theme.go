package theme

import (
	"strings"

	"github.com/charmbracelet/lipgloss"

	"tie/config"
)

var (
	Bg, PanelBg, Border, Fg, Muted, Accent lipgloss.Color
	Success, ModalBorder                   lipgloss.Color
	SelBg, MatchBg, CursorRow, HoverBg     lipgloss.Color
	ErrorFg, WarnFg                        lipgloss.Color
	Gutter, GutterActive                   lipgloss.Style
	TreeSel, TreeHover, TreeDrop           lipgloss.Style
	TabBar, Tab, TabActive, TabHover       lipgloss.Style
	Status, StatusMuted, Prompt            lipgloss.Style
)

var Generation int

func Apply(t config.Theme) {
	Generation++
	Bg, PanelBg, Border = lipgloss.Color(t.Background), lipgloss.Color(t.PanelBackground), lipgloss.Color(t.Border)
	Fg, Muted, Accent = lipgloss.Color(t.Foreground), lipgloss.Color(t.Muted), lipgloss.Color(t.Accent)
	Success, ModalBorder = orAccent(t.Success), orAccent(t.ModalBorder)
	SelBg, MatchBg, CursorRow = lipgloss.Color(t.Selection), lipgloss.Color(t.SearchMatch), lipgloss.Color(t.CursorLine)
	ErrorFg, WarnFg = lipgloss.Color(t.Error), lipgloss.Color(t.Warning)
	bright, dark, statusBg := lipgloss.Color(t.BrightText), lipgloss.Color(t.DarkText), lipgloss.Color(t.StatusBar)

	Gutter = lipgloss.NewStyle().Foreground(Muted)
	GutterActive = lipgloss.NewStyle().Foreground(Fg)
	TreeSel = lipgloss.NewStyle().Background(SelBg).Foreground(bright)
	HoverBg = CursorRow

	if t.CursorLine == "" {
		HoverBg = Border
	}

	TreeHover = lipgloss.NewStyle().Background(HoverBg)
	TreeDrop = lipgloss.NewStyle().Background(HoverBg).Foreground(bright)
	TabBar = lipgloss.NewStyle().Background(PanelBg)
	Tab = lipgloss.NewStyle().Foreground(Muted)
	TabActive = lipgloss.NewStyle().Foreground(bright)
	TabHover = lipgloss.NewStyle().Foreground(Fg)
	Status = lipgloss.NewStyle().Background(Accent).Foreground(dark)
	StatusMuted = lipgloss.NewStyle().Background(statusBg).Foreground(Fg)
	Prompt = lipgloss.NewStyle().Background(statusBg).Foreground(bright)
	git = t.Git
	applyFills()
	TreeSel = lipgloss.NewStyle().Background(TreeSelected).Foreground(Fg)
	TreeHover = lipgloss.NewStyle().Background(TreeHoverFill)
	TreeDrop = TreeHover.Foreground(Fg)
}

var git map[string]config.Marker

func GitStatus(name string) (lipgloss.Style, string) {
	marker := git[name]

	return lipgloss.NewStyle().Foreground(lipgloss.Color(marker.Color)), marker.Badge
}

// GitRule is the colour of the gutter line beside a changed line, the footer's colour for that change.
func GitRule(change string) lipgloss.Color {
	if marker, ok := git[change]; ok {
		return lipgloss.Color(marker.Color)
	}

	return Border
}

const reset = "\x1b[0m"

func PaintBackground(screen string) string {
	if Bg == "" {
		return screen
	}

	sequence := lipgloss.ColorProfile().Color(string(Bg)).Sequence(true)

	if sequence == "" {
		return screen
	}

	background := "\x1b[" + sequence + "m"

	return background + strings.ReplaceAll(screen, reset, reset+background) + reset
}

func orAccent(color string) lipgloss.Color {
	if color == "" {
		return Accent
	}

	return lipgloss.Color(color)
}

var PopupBorder = lipgloss.Border{
	Top: "▔", Bottom: "▁", Left: "▏", Right: "▕",
	TopLeft: "🭽", TopRight: "🭾", BottomLeft: "🭼", BottomRight: "🭿",
}

// Button is a dialog-style button; the primary one is the default choice.
func Button(primary, hovered bool) lipgloss.Style {
	style := lipgloss.NewStyle().Foreground(Muted)

	if primary {
		style = lipgloss.NewStyle().Foreground(Accent).Bold(true)
	}

	if hovered {
		style = style.Background(SelBg)
	}

	return style.Padding(0, 1)
}

func Modal() lipgloss.Style {
	return lipgloss.NewStyle().Border(PopupBorder).BorderForeground(ModalBorder)
}
