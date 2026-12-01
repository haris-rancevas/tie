package theme

import (
	"strings"

	"github.com/charmbracelet/lipgloss"

	"ide/config"
)

var (
	Bg, PanelBg, Border, Fg, Muted, Accent lipgloss.Color
	Success, ModalBorder                   lipgloss.Color
	SelBg, MatchBg, CursorRow, HoverBg     lipgloss.Color
	ErrorFg, WarnFg, DarkText              lipgloss.Color
	Gutter, GutterActive                   lipgloss.Style
	TreeSel, TreeHover                     lipgloss.Style
	TabBar, Tab, TabActive, TabHover       lipgloss.Style
	Status, StatusMuted, Prompt            lipgloss.Style
)

var Generation int

func init() { Apply(config.Default().Theme) }

func Apply(t config.Theme) {
	Generation++
	Bg, PanelBg, Border = lipgloss.Color(t.Background), lipgloss.Color(t.PanelBackground), lipgloss.Color(t.Border)
	Fg, Muted, Accent = lipgloss.Color(t.Foreground), lipgloss.Color(t.Muted), lipgloss.Color(t.Accent)
	Success, ModalBorder = orAccent(t.Success), orAccent(t.ModalBorder)
	SelBg, MatchBg, CursorRow = lipgloss.Color(t.Selection), lipgloss.Color(t.SearchMatch), lipgloss.Color(t.CursorLine)
	ErrorFg, WarnFg = lipgloss.Color(t.Error), lipgloss.Color(t.Warning)
	bright, statusBg := lipgloss.Color(t.BrightText), lipgloss.Color(t.StatusBar)
	DarkText = lipgloss.Color(t.DarkText)
	dark := DarkText

	Gutter = lipgloss.NewStyle().Foreground(Muted)
	GutterActive = lipgloss.NewStyle().Foreground(Fg)
	TreeSel = lipgloss.NewStyle().Background(SelBg).Foreground(bright)
	HoverBg = CursorRow
	if t.CursorLine == "" {
		HoverBg = Border
	}
	TreeHover = lipgloss.NewStyle().Background(HoverBg)
	TabBar = lipgloss.NewStyle().Background(PanelBg)
	Tab = lipgloss.NewStyle().Foreground(Muted)
	TabActive = lipgloss.NewStyle().Foreground(bright).Bold(true)
	TabHover = lipgloss.NewStyle().Foreground(Fg)
	Status = lipgloss.NewStyle().Background(Accent).Foreground(dark)
	StatusMuted = lipgloss.NewStyle().Background(statusBg).Foreground(Fg)
	Prompt = lipgloss.NewStyle().Background(statusBg).Foreground(bright)
	git, gitGutter = t.Git, t.GitGutter
}

var git, gitGutter map[string]config.Marker

func GitStatus(name string) (lipgloss.Style, string) {
	marker := git[name]
	return lipgloss.NewStyle().Foreground(lipgloss.Color(marker.Color)), marker.Badge
}

func GitGutter(name string) string {
	marker, ok := gitGutter[name]
	if !ok {
		return " "
	}
	return lipgloss.NewStyle().Foreground(lipgloss.Color(marker.Color)).Render(marker.Glyph)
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

func Modal() lipgloss.Style {
	return lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(ModalBorder)
}
