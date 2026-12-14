package fade

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/ansi/kitty"
	"github.com/lucasb-eyer/go-colorful"

	"tie/internal/ui/theme"
)

const (
	Width    = 4
	fadeRows = 1
)

func fadeTarget() lipgloss.Color {
	if theme.Bg != "" {
		return theme.Bg
	}

	return theme.Border
}

func Color(step, steps int) (lipgloss.Color, bool) {
	from, errFrom := colorful.Hex(string(theme.Muted))
	to, errTo := colorful.Hex(string(fadeTarget()))

	if errFrom != nil || errTo != nil {
		return "", false
	}

	nearness := float64(step+1) / float64(steps+1)

	return lipgloss.Color(to.BlendRgb(from, nearness).Hex()), true
}

func fadedCells(s string, from, to int, stepAt func(cell int) int) string {
	var out strings.Builder

	for cell := from; cell < to; cell++ {
		part := ansi.Cut(s, cell, cell+1)
		// The foreground encodes the image ID. Recoloring it loses the image.
		if strings.ContainsRune(part, kitty.Placeholder) {
			out.WriteString(part)
			continue
		}
		char := ansi.Strip(part)
		color, ok := Color(stepAt(cell), Width)

		if !ok {
			return ansi.Cut(s, from, to)
		}

		out.WriteString(lipgloss.NewStyle().Foreground(color).Render(char))
	}

	return out.String()
}

func Edges(s string, width int, left, right bool) string {
	if width < 2*Width {
		return s
	}

	return fadeLeft(fadeRight(s, width, right), width, left)
}

func fadeLeft(s string, width int, fade bool) string {
	if !fade {
		return s
	}

	return fadedCells(s, 0, Width, func(cell int) int { return cell }) + ansi.Cut(s, Width, width)
}

func fadeRight(s string, width int, fade bool) string {
	if !fade {
		return s
	}

	return ansi.Cut(s, 0, width-Width) + fadedCells(s, width-Width, width, func(cell int) int { return width - 1 - cell })
}

const NoRow = -1

func Rows(view string, top, bottom bool, keep int) string {
	lines := strings.Split(view, "\n")

	if len(lines) < 2*fadeRows {
		return view
	}

	for k := range fadeRows {
		fadeRow(lines, k, k, top && k != keep)
		fadeRow(lines, len(lines)-1-k, k, bottom && len(lines)-1-k != keep)
	}

	return strings.Join(lines, "\n")
}

func fadeRow(lines []string, row, step int, fade bool) {
	if color, ok := Color(step, fadeRows); ok && fade && !strings.ContainsRune(lines[row], kitty.Placeholder) {
		lines[row] = lipgloss.NewStyle().Foreground(color).Render(ansi.Strip(lines[row]))
	}
}
