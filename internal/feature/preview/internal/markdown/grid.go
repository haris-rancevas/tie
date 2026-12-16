package markdown

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	east "github.com/yuin/goldmark/extension/ast"

	"tie/internal/ui/theme"
)

const columnGap = " "

func grid(rows [][]cell, widths []int, closedRows bool) []line {
	border := lipgloss.NewStyle().Foreground(theme.Border)
	total := lipgloss.Width(strings.Repeat(columnGap, max(0, len(widths)-1)))

	for _, w := range widths {
		total += w + 2*cellPadding
	}

	rule := line{text: border.Render(strings.Repeat(ruleGlyph, total))}
	pad := strings.Repeat(" ", cellPadding)
	var out []line

	for r, row := range rows {
		height := 0

		for _, c := range row {
			height = max(height, len(c.lines))
		}

		for y := range height {
			var l line
			var text string

			for i, w := range widths {
				var part line

				if i < len(row) && y < len(row[i].lines) {
					part = row[i].lines[y]
				}

				align := east.AlignLeft

				if i < len(row) {
					align = row[i].align
				}

				if i > 0 {
					text += columnGap
				}

				left, right := alignGap(align, w-part.width())
				x := lipgloss.Width(text) + cellPadding + left
				l.spots = append(l.spots, moved(part.spots, x)...)
				text += pad + strings.Repeat(" ", left) + part.text + strings.Repeat(" ", right) + pad
			}

			l.text = text
			out = append(out, l)
		}

		switch {
		case closedRows:
			out = append(out, rule)
		case r < len(rows)-1:
			out = append(out, line{}, rule, line{})
		}
	}

	return out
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
