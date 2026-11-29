package theme

import (
	"github.com/charmbracelet/lipgloss"

	"ide/config"
)

var (
	Bg, PanelBg, Border, Fg, Muted, Accent lipgloss.Color
	SelBg, MatchBg, CursorRow              lipgloss.Color
	ErrorFg, WarnFg                        lipgloss.Color
	Gutter, GutterActive, Dir              lipgloss.Style
	TreeSel, TreeHover                     lipgloss.Style
	TabBar, Tab, TabActive, TabHover       lipgloss.Style
	Status, StatusMuted, Prompt            lipgloss.Style
	Artwork                                lipgloss.Style
)

var Generation int

func init() { Apply(config.Default().Theme) }

func Apply(t config.Theme) {
	Generation++
	Bg, PanelBg, Border = lipgloss.Color(t.Background), lipgloss.Color(t.PanelBackground), lipgloss.Color(t.Border)
	Fg, Muted, Accent = lipgloss.Color(t.Foreground), lipgloss.Color(t.Muted), lipgloss.Color(t.Accent)
	SelBg, MatchBg, CursorRow = lipgloss.Color(t.Selection), lipgloss.Color(t.SearchMatch), lipgloss.Color(t.CursorLine)
	ErrorFg, WarnFg = lipgloss.Color(t.Error), lipgloss.Color(t.Warning)
	bright, dark, statusBg := lipgloss.Color(t.BrightText), lipgloss.Color(t.DarkText), lipgloss.Color(t.StatusBar)

	Gutter = lipgloss.NewStyle().Foreground(Muted)
	GutterActive = lipgloss.NewStyle().Foreground(Fg)
	Dir = lipgloss.NewStyle().Foreground(Fg).Bold(true)
	TreeSel = lipgloss.NewStyle().Background(SelBg).Foreground(bright)
	TreeHover = lipgloss.NewStyle().Background(CursorRow)
	TabBar = lipgloss.NewStyle().Background(PanelBg)
	Tab = lipgloss.NewStyle().Background(PanelBg).Foreground(Muted)
	TabActive = lipgloss.NewStyle().Background(Bg).Foreground(bright).Bold(true)
	TabHover = lipgloss.NewStyle().Background(CursorRow).Foreground(Fg)
	Status = lipgloss.NewStyle().Background(Accent).Foreground(dark)
	StatusMuted = lipgloss.NewStyle().Background(statusBg).Foreground(Fg)
	Prompt = lipgloss.NewStyle().Background(statusBg).Foreground(bright)
	git, gitGutter = t.Git, t.GitGutter
	Artwork = lipgloss.NewStyle().Foreground(lipgloss.Color(t.Artwork))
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
