package theme

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/lucasb-eyer/go-colorful"

	"ide/config"
)

var (
	Bg, PanelBg, Border, Fg, Muted, Accent lipgloss.Color
	Secondary, Success                     lipgloss.Color
	SelBg, MatchBg, CursorRow              lipgloss.Color
	ErrorFg, WarnFg                        lipgloss.Color
	Gutter, GutterActive                   lipgloss.Style
	TreeSel, TreeHover                     lipgloss.Style
	TabBar, Tab, TabActive, TabHover       lipgloss.Style
	StatusSeparator                        lipgloss.Style
	Status, StatusMuted, Prompt            lipgloss.Style
)

var Generation int

func init() { Apply(config.Default().ActiveTheme()) }

func Apply(t config.Theme) {
	Generation++
	Bg, PanelBg, Border = lipgloss.Color(t.Background), lipgloss.Color(t.PanelBackground), lipgloss.Color(t.Border)
	Fg, Muted, Accent = lipgloss.Color(t.Foreground), lipgloss.Color(t.Muted), lipgloss.Color(t.Accent)
	Secondary, Success = orAccent(t.Secondary), orAccent(t.Success)
	SelBg, MatchBg, CursorRow = lipgloss.Color(t.Selection), lipgloss.Color(t.SearchMatch), lipgloss.Color(t.CursorLine)
	ErrorFg, WarnFg = lipgloss.Color(t.Error), lipgloss.Color(t.Warning)
	bright, dark, statusBg := lipgloss.Color(t.BrightText), lipgloss.Color(t.DarkText), lipgloss.Color(t.StatusBar)

	Gutter = lipgloss.NewStyle().Foreground(Muted)
	GutterActive = lipgloss.NewStyle().Foreground(Fg)
	TreeSel = lipgloss.NewStyle().Background(SelBg).Foreground(bright)
	TreeHover = lipgloss.NewStyle().Background(CursorRow)
	TabBar = lipgloss.NewStyle().Background(PanelBg)
	Tab = lipgloss.NewStyle().Foreground(Muted)
	TabActive = lipgloss.NewStyle().Foreground(bright).Bold(true)
	TabHover = lipgloss.NewStyle().Foreground(Fg)
	Status = lipgloss.NewStyle().Background(Accent).Foreground(dark)
	StatusMuted = lipgloss.NewStyle().Background(statusBg).Foreground(Fg)
	StatusSeparator = StatusMuted.Foreground(Border)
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
	sequence := lipgloss.ColorProfile().Color(string(Bg)).Sequence(true)
	if sequence == "" {
		return screen
	}
	background := "\x1b[" + sequence + "m"
	return background + strings.ReplaceAll(screen, reset, reset+background) + reset
}

func Gradient(text string) string {
	from, _ := colorful.Hex(string(Accent))
	to, _ := colorful.Hex(string(Secondary))
	runes := []rune(text)
	var out strings.Builder
	for i, r := range runes {
		step := float64(i) / float64(max(1, len(runes)-1))
		out.WriteString(TabBar.Foreground(lipgloss.Color(from.BlendHcl(to, step).Clamped().Hex())).Render(string(r)))
	}
	return out.String()
}

func orAccent(color string) lipgloss.Color {
	if color == "" {
		return Accent
	}
	return lipgloss.Color(color)
}
