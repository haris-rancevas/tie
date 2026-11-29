package app

import (
	"strings"

	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"ide/internal/theme"
)

const (
	popupW     = 72
	popupLines = 16
)

var popupBox = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(theme.Accent).Padding(0, 1)

func (m *Model) renderPopup(md string) string {
	lines := strings.Split(m.markdown(md), "\n")
	return popupBox.Render(strings.Join(fitPopup(lines), "\n"))
}

func (m *Model) markdown(md string) string {
	renderer, err := m.markdownRenderer()
	if err != nil {
		return md
	}
	rendered, err := renderer.Render(md)
	if err != nil {
		return md
	}
	return strings.Trim(rendered, "\n")
}

func (m *Model) markdownRenderer() (*glamour.TermRenderer, error) {
	if m.md != nil {
		return m.md, nil
	}
	var err error
	m.md, err = glamour.NewTermRenderer(glamour.WithStandardStyle("dark"), glamour.WithWordWrap(popupW-4))
	return m.md, err
}

func fitPopup(lines []string) []string {
	if len(lines) > popupLines {
		lines = append(lines[:popupLines-1], theme.Gutter.Render("…"))
	}
	fitted := make([]string, len(lines))
	for i, l := range lines {
		fitted[i] = ansi.Truncate(l, popupW-4, "…")
	}
	return fitted
}

func (m *Model) placePopup(base string) string {
	box := m.hover.popup
	bw, bh := lipgloss.Width(box), lipgloss.Height(box)
	x := max(0, min(m.hover.x, m.w-bw))
	y := m.hover.y + 1
	if y+bh > m.h-1 {
		y = max(0, m.hover.y-bh)
	}
	return overlay(base, box, x, y)
}

func overlay(base, box string, x, y int) string {
	lines := strings.Split(base, "\n")
	for i, bl := range strings.Split(box, "\n") {
		row := y + i
		if row < 0 || row >= len(lines) {
			continue
		}
		line := lines[row]
		left := ansi.Truncate(line, x, "")
		if pad := x - ansi.StringWidth(left); pad > 0 {
			left += strings.Repeat(" ", pad)
		}
		right := ansi.TruncateLeft(line, x+ansi.StringWidth(bl), "")
		lines[row] = left + bl + right
	}
	return strings.Join(lines, "\n")
}
