package tabs

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/lucasb-eyer/go-colorful"

	"ide/internal/theme"
)

const fadeWidth = 4

func fadeTarget() lipgloss.Color {
	if theme.Bg != "" {
		return theme.Bg
	}
	return theme.Border
}

func fadeColor(step int) (lipgloss.Color, bool) {
	from, errFrom := colorful.Hex(string(theme.Muted))
	to, errTo := colorful.Hex(string(fadeTarget()))
	if errFrom != nil || errTo != nil {
		return "", false
	}
	nearness := float64(step+1) / float64(fadeWidth+1)
	return lipgloss.Color(to.BlendRgb(from, nearness).Hex()), true
}

func fadedCells(s string, from, to int, stepAt func(cell int) int) string {
	var out strings.Builder
	for cell := from; cell < to; cell++ {
		char := ansi.Strip(ansi.Cut(s, cell, cell+1))
		color, ok := fadeColor(stepAt(cell))
		if !ok {
			return ansi.Cut(s, from, to)
		}
		out.WriteString(lipgloss.NewStyle().Foreground(color).Render(char))
	}
	return out.String()
}

func fadeEdges(s string, width int, left, right bool) string {
	if width < 2*fadeWidth {
		return s
	}
	return fadeLeft(fadeRight(s, width, right), width, left)
}

func fadeLeft(s string, width int, fade bool) string {
	if !fade {
		return s
	}
	return fadedCells(s, 0, fadeWidth, func(cell int) int { return cell }) + ansi.Cut(s, fadeWidth, width)
}

func fadeRight(s string, width int, fade bool) string {
	if !fade {
		return s
	}
	return ansi.Cut(s, 0, width-fadeWidth) + fadedCells(s, width-fadeWidth, width, func(cell int) int { return width - 1 - cell })
}
