package tree

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"tie/internal/core/diag"
	"tie/internal/core/git"
	"tie/internal/feature/explorer/internal/tree/internal/listing"
	"tie/internal/ui"
	"tie/internal/ui/icons"
	"tie/internal/ui/theme"
)

const (
	noChevron     = "  "
	indentUnit    = "  "
	cellGap       = " "
	minNameGap    = 1
	ellipsis      = "…"
	pillEnds      = 2
	gitBadgeWidth = 1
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

// row draws a highlighted row as a rounded pill, like Pierre Trees.
func (m *tree) row(i int, focused bool) string {
	style, bg := m.rowStyle(i, focused)
	line := m.render(m.nodes[i], style, bg)
	fill, filled := bg.(lipgloss.Color)

	if !filled || m.w < pillEnds {
		return line
	}

	return icons.Rounded("left", fill) + ansi.Cut(line, 1, m.w-1) + icons.Rounded("right", fill)
}

func (m *tree) render(n listing.Node, style lipgloss.Style, bg lipgloss.TerminalColor) string {
	gitName, gitBadge := m.gitStyle(n, m.dimmed(n, style))
	badges := m.badges(n, style, gitName.Render(gitBadge))
	prefix := m.indent(n.Depth, style, bg) + style.Render(cellGap) + m.slot(n, bg) + style.Render(cellGap)
	icon := ""
	if n.Dir {
		icon = m.icon(n).Prefix(bg)
	}
	nameWidth := m.w - lipgloss.Width(prefix) - lipgloss.Width(icon) - minNameGap - lipgloss.Width(badges) - len(cellGap)
	name := truncate(filepath.Base(n.Path), nameWidth)

	if m.editing(n) {
		name = m.editInput(style, nameWidth)
	}

	gap := strings.Repeat(cellGap, max(minNameGap, nameWidth-lipgloss.Width(name)+len(cellGap)))

	return prefix + icon + m.problemColor(n, gitName).Render(name) + style.Render(gap) + badges + style.Render(cellGap)
}

func (m *tree) editInput(style lipgloss.Style, width int) string {
	m.edit.input.Width = max(0, width-1)
	m.edit.input.TextStyle, m.edit.input.Cursor.TextStyle = style, style

	return m.edit.input.View()
}

func (m *tree) icon(n listing.Node) icons.Icon {
	if m.isDimmed(n) {
		return icons.Faded(n.Path, n.Dir, m.expanded[n.Path])
	}

	return icons.For(n.Path, n.Dir, m.expanded[n.Path])
}

func (m *tree) isDimmed(n listing.Node) bool {
	return n.Path != newItemRow && strings.HasPrefix(filepath.Base(n.Path), hiddenPrefix) || m.ignored[n.Path]
}

func (m *tree) dimmed(n listing.Node, style lipgloss.Style) lipgloss.Style {
	if m.isDimmed(n) {
		return style.Foreground(theme.Muted).Italic(true)
	}

	return style
}

func (m *tree) gitStyle(n listing.Node, row lipgloss.Style) (lipgloss.Style, string) {
	status := m.gitStatuses[n.Path]

	if status == git.Unmodified {
		return row, ""
	}

	color, badge := theme.GitStatus(status.String())

	if n.Dir {
		badge = ""
	}

	return row.Foreground(color.GetForeground()), badge
}

func (m *tree) problemColor(n listing.Node, name lipgloss.Style) lipgloss.Style {
	if worst := m.worstInside[n.Path]; worst != noSeverity {
		return name.Foreground(ui.SeverityColor(worst))
	}

	return name
}

func (m *tree) badges(n listing.Node, row lipgloss.Style, gitBadge string) string {
	var parts []string

	for _, severity := range diag.Problems() {
		if count := m.problems[n.Path].Of(severity); count > 0 {
			parts = append(parts, ui.Count(ui.SeverityGlyph(severity), fmt.Sprint(count), ui.SeverityColor(severity), row))
		}
	}

	if len(parts) == 0 {
		return gitBadge
	}

	if gitBadge == "" {
		gitBadge = row.Render(strings.Repeat(" ", gitBadgeWidth))
	}

	return strings.Join(append(parts, gitBadge), row.Render(cellGap))
}

// indent shows a guide under each folder the row sits in while the pointer is over the tree.
// A highlighted row can be filled with the guide's own colour, so there the guide is mixed from the fill.
func (m *tree) indent(depth int, style lipgloss.Style, bg lipgloss.TerminalColor) string {
	if !m.pointed {
		return style.Render(strings.Repeat(indentUnit, depth))
	}

	color := theme.Border

	if fill, filled := bg.(lipgloss.Color); filled {
		color = theme.Over(fill)
	}

	guide := style.Foreground(color).Render(icons.UI().IndentGuide)

	return strings.Repeat(style.Render(cellGap)+guide, depth)
}

// slot holds a folder's chevron or a file's icon, so both line up.
func (m *tree) slot(n listing.Node, bg lipgloss.TerminalColor) string {
	glyph := m.icon(n).Glyph

	if n.Dir {
		glyph = icons.Disclosure(m.expanded[n.Path], m.isDimmed(n))
	}

	return lipgloss.NewStyle().Background(bg).Width(lipgloss.Width(noChevron)).Render(glyph)
}

func (m *tree) rowStyle(i int, focused bool) (lipgloss.Style, lipgloss.TerminalColor) {
	switch {
	case m.dragMoved():
		return m.dragRowStyle(i)
	case i == m.cursor && focused, m.nodes[i].Path == m.active, m.editing(m.nodes[i]):
		return theme.TreeSel, theme.TreeSelected
	case i == m.cursor || i == m.hover:
		return theme.TreeHover, theme.TreeHoverFill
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
