package markdown

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	east "github.com/yuin/goldmark/extension/ast"

	"tie/internal/ui/theme"
)

func grid(rows [][]cell, widths []int, ruleAfter func(row int) bool) []line {
	border := lipgloss.NewStyle().Foreground(theme.Border)
	edge := func(left, middle, right string) line {
		parts := make([]string, len(widths))

		for i, w := range widths {
			parts[i] = strings.Repeat("─", w+2*cellPadding)
		}

		return line{text: border.Render(left + strings.Join(parts, middle) + right)}
	}

	bar, pad := border.Render("│"), strings.Repeat(" ", cellPadding)
	out := []line{edge("╭", "┬", "╮")}

	for r, row := range rows {
		height := 0

		for _, c := range row {
			height = max(height, len(c.lines))
		}

		for y := range height {
			var l line
			text := bar

			for i, w := range widths {
				var part line

				if i < len(row) && y < len(row[i].lines) {
					part = row[i].lines[y]
				}

				align := east.AlignLeft

				if i < len(row) {
					align = row[i].align
				}

				left, right := alignGap(align, w-part.width())
				x := lipgloss.Width(text) + cellPadding + left
				l.spots = append(l.spots, moved(part.spots, x)...)
				text += pad + strings.Repeat(" ", left) + part.text + strings.Repeat(" ", right) + pad + bar
			}

			l.text = text
			out = append(out, l)
		}

		if r < len(rows)-1 && ruleAfter(r) {
			out = append(out, edge("├", "┼", "┤"))
		}
	}

	return append(out, edge("╰", "┴", "╯"))
}

func alignGap(align east.Alignment, gap int) (left, right int) {
	gap = max(0, gap)

	switch align {
	case east.AlignRight:
		return gap, 0
	case east.AlignCenter:
		return gap / 2, gap - gap/2
	}

	return 0, gap
}
