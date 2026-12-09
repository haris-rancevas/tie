package explorer

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"tie/internal/core/git"
	"tie/internal/feature/editor"
	"tie/internal/ui"
	"tie/internal/ui/icons"
	"tie/internal/ui/theme"
)

const (
	noChevron  = "  "
	indentUnit = "  "
	cellGap    = " "
	iconCells  = 2
	minNameGap = 1
	ellipsis   = "…"
)

func (m *tree) view(focused bool) string {
	var lines []string

	for _, i := range m.listed()[min(m.firstVisible, len(m.listed())):] {
		if len(lines) == m.h {
			break
		}

		lines = append(lines, m.row(i, focused))
	}

	return strings.Join(m.withDragImage(lines), "\n")
}

func (m *tree) row(i int, focused bool) string {
	style, bg := m.rowStyle(i, focused)

	return m.render(m.nodes[i], style, bg)
}

func (m *tree) render(n node, style lipgloss.Style, bg lipgloss.TerminalColor) string {
	gitName, gitBadge := m.gitStyle(n, m.dimmed(n, style))
	badges := m.badges(n, style, gitName.Render(gitBadge))
	prefix := strings.Repeat(indentUnit, n.depth) + cellGap + m.chevron(n)
	icon := icons.For(n.path, n.dir, m.expanded[n.path])
	nameWidth := m.w - lipgloss.Width(prefix) - iconCells - len(cellGap) - lipgloss.Width(badges) - len(cellGap)
	name := truncate(filepath.Base(n.path), nameWidth)
	gap := strings.Repeat(cellGap, max(minNameGap, nameWidth-lipgloss.Width(name)+len(cellGap)))

	return style.Render(prefix) + icon.Render(bg) + m.problemColor(n, gitName).Render(cellGap+name) + style.Render(gap) + badges + style.Render(cellGap)
}

func (m *tree) dimmed(n node, style lipgloss.Style) lipgloss.Style {
	if strings.HasPrefix(filepath.Base(n.path), hiddenPrefix) || m.ignored[n.path] {
		return style.Foreground(theme.Muted).Italic(true)
	}

	return style
}

func (m *tree) gitStyle(n node, row lipgloss.Style) (lipgloss.Style, string) {
	status := m.gitStatuses[n.path]

	if status == git.Unmodified {
		return row, ""
	}

	color, badge := theme.GitStatus(status.String())

	if n.dir {
		badge = ""
	}

	return row.Foreground(color.GetForeground()), badge
}

func (m *tree) problemColor(n node, name lipgloss.Style) lipgloss.Style {
	if worst := m.worstInside[n.path]; worst != noSeverity {
		return name.Foreground(worst.Color())
	}

	return name
}

func (m *tree) badges(n node, row lipgloss.Style, gitBadge string) string {
	var parts []string

	for _, severity := range editor.Problems {
		if count := m.problems[n.path].Of(severity); count > 0 {
			parts = append(parts, ui.Count(severity.Glyph(), fmt.Sprint(count), severity.Color(), row))
		}
	}

	if gitBadge != "" {
		parts = append(parts, gitBadge)
	}

	return strings.Join(parts, row.Render(cellGap))
}

func (m *tree) chevron(n node) string {
	switch {
	case !n.dir:
		return noChevron
	case m.expanded[n.path]:
		return icons.UI().Expanded + cellGap
	default:
		return icons.UI().Collapsed + cellGap
	}
}

func (m *tree) rowStyle(i int, focused bool) (lipgloss.Style, lipgloss.TerminalColor) {
	switch {
	case m.dragMoved():
		return m.dragRowStyle(i)
	case i == m.cursor && focused, m.nodes[i].path == m.active:
		return theme.TreeSel, theme.SelBg
	case i == m.cursor || i == m.hover:
		return theme.TreeHover, theme.HoverBg
	default:
		return plainRow()
	}
}

func truncate(s string, w int) string {
	if w <= 0 {
		return ""
	}

	if lipgloss.Width(s) <= w {
		return s
	}

	r := []rune(s)

	for len(r) > 0 && lipgloss.Width(string(r)) > w-lipgloss.Width(ellipsis) {
		r = r[:len(r)-1]
	}

	return string(r) + ellipsis
}
