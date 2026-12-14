package rendering

import (
	"github.com/charmbracelet/lipgloss"

	"tie/internal/core/diag"
	"tie/internal/ui/theme"
)

type Cell struct {
	Fg                          lipgloss.Color
	Sel, Match, Cur, Line, Link bool
	Diag                        diag.Severity
}

var styleCache = struct {
	themeGeneration int
	styles          map[Cell]lipgloss.Style
}{}

func (c Cell) style() lipgloss.Style {
	if styleCache.styles == nil || styleCache.themeGeneration != theme.Generation {
		styleCache.styles, styleCache.themeGeneration = map[Cell]lipgloss.Style{}, theme.Generation
	}

	if s, ok := styleCache.styles[c]; ok {
		return s
	}

	s := lipgloss.NewStyle().
		Foreground(c.Fg).
		Background(c.background()).
		Reverse(c.Cur).
		Underline(c.Diag.IsProblem() || c.Link)
	styleCache.styles[c] = s

	return s
}

func (c Cell) background() lipgloss.TerminalColor {
	switch {
	case c.Sel:
		return theme.SelBg
	case c.Match:
		return theme.MatchBg
	case c.Line:
		return theme.CursorRow
	default:
		return lipgloss.NoColor{}
	}
}
