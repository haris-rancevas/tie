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

// renderPopup turns hover markdown into a bordered box.
func (m *Model) renderPopup(md string) string {
	if m.md == nil {
		m.md, _ = glamour.NewTermRenderer(glamour.WithStandardStyle("dark"), glamour.WithWordWrap(popupW-4))
	}
	out := md
	if m.md != nil {
		if r, err := m.md.Render(md); err == nil {
			out = strings.Trim(r, "\n")
		}
	}
	lines := strings.Split(out, "\n")
	if len(lines) > popupLines {
		lines = append(lines[:popupLines-1], theme.Gutter.Render("…"))
	}
	for i, l := range lines {
		lines[i] = ansi.Truncate(l, popupW-4, "…")
	}
	return popupBox.Render(strings.Join(lines, "\n"))
}

// placePopup positions the box below the anchor (above if no room), inside the screen.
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

// overlay draws box over base with its top-left corner at (x, y).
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
