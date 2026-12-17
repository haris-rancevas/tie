package statusbar

import (
	"path/filepath"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"tie/config"
)

const (
	groupGap        = 2
	minSqueezeWidth = 8
	ellipsis        = "…"
)

func fit(segments map[string]segment, layout config.StatusBar, width int) map[string]segment {
	for _, name := range layout.Drop {
		for over := overflow(segments, layout, width); over > 0 && segments[name].Text != ""; over = overflow(segments, layout, width) {
			smaller := segments[name].shrunk(over)

			if smaller.Text == segments[name].Text {
				break
			}

			segments[name] = smaller
		}
	}

	return segments
}

func overflow(segments map[string]segment, layout config.StatusBar, width int) int {
	left, _ := render(layout.Left, segments, padding, noHover)
	right, _ := render(layout.Right, segments, 0, noHover)
	middle, _ := render(layout.Center, segments, 0, noHover)
	centered := 0

	if middle != "" {
		centered = lipgloss.Width(middle) + groupGap
	}

	return padding + lipgloss.Width(left) + groupGap + centered + lipgloss.Width(right) - width
}

func (s segment) shrunk(overflow int) segment {
	if s.Shrink == nil {
		return segment{}
	}

	return s.Shrink(overflow)
}

func squeeze(text string, overflow int) (string, bool) {
	keep := lipgloss.Width(text) - overflow

	if keep < minSqueezeWidth {
		return "", false
	}

	return ansi.Truncate(text, keep, ellipsis), true
}

func message(text string) segment {
	item := plain(text)
	item.Shrink = func(overflow int) segment {
		if squeezed, ok := squeeze(text, overflow); ok {
			return message(squeezed)
		}

		return segment{}
	}

	return item
}

func shorterPath(path string) string {
	first, rest, nested := strings.Cut(path, "/")

	if nested && strings.Contains(rest, "/") && !strings.HasPrefix(rest, ellipsis+"/") {
		return first + "/" + ellipsis + "/" + filepath.Base(path)
	}

	return filepath.Base(path)
}
