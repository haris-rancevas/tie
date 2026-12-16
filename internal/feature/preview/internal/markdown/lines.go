package markdown

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func shift(lines []line, by int) []line {
	return prefix(lines, strings.Repeat(" ", by), strings.Repeat(" ", by))
}

func prefix(lines []line, first, rest string) []line {
	out := make([]line, len(lines))

	for i, l := range lines {
		lead := rest

		if i == 0 {
			lead = first
		}

		if l.text == "" && strings.TrimSpace(lead) == "" {
			continue
		}

		out[i] = line{text: lead + l.text, spots: moved(l.spots, lipgloss.Width(lead))}
	}

	return out
}

func moved(spots []spot, by int) []spot {
	out := make([]spot, len(spots))

	for i, s := range spots {
		out[i] = spot{from: s.from + by, to: s.to + by, target: s.target, copy: s.copy, plain: s.plain}
	}

	return out
}

func centered(lines []line, width int) []line {
	out := make([]line, len(lines))

	for i, l := range lines {
		out[i] = prefix([]line{l}, strings.Repeat(" ", max(0, (width-l.width())/2)), "")[0]
	}

	return out
}

func joinBlocks(blocks ...[]line) []line {
	var out []line

	for _, b := range blocks {
		if len(b) == 0 {
			continue
		}

		if len(out) > 0 {
			out = append(out, line{})
		}

		out = append(out, b...)
	}

	return out
}
