package palette

import (
	"slices"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"tie/internal/ui/icons"
	"tie/internal/ui/theme"
)

func (p *Model) checkColumn(entry Entry) string {
	if !slices.ContainsFunc(p.matches, func(e Entry) bool { return e.Toggle }) {
		return ""
	}

	mark := ""

	switch {
	case entry.Toggle && entry.Checked:
		mark = icons.UI().Check
	case entry.Toggle:
		mark = icons.UI().Unchecked
	}

	return mark + strings.Repeat(" ", checkWidth-lipgloss.Width(mark))
}

func (p *Model) listHeight() int { return max(1, p.h-4-p.hintRows()) }

func (p *Model) hintRows() int {
	if p.input.Value() == "" {
		return 1
	}

	return 0
}

func (p *Model) firstVisible() int { return max(0, p.cursor-p.listHeight()+1) }

func (p *Model) visibleCount() int { return min(p.listHeight(), len(p.matches)-p.firstVisible()) }

func (p *Model) View() string {
	width := max(10, p.w-2)
	rows := []string{theme.Prompt.Width(width).Render(" " + p.input.View())}

	if p.input.Value() == "" {
		rows = append(rows, theme.Gutter.Render(" "+ansi.Truncate(hints(), width-2, "…")))
	}

	p.rowsTop = p.y + 1 + len(rows)
	start := p.firstVisible()

	for i := start; i < start+p.visibleCount(); i++ {
		rows = append(rows, p.row(i, width))
	}

	if len(p.matches) == 0 {
		rows = append(rows, theme.Gutter.Render(" "+p.emptyMessage()))
	}

	frame := theme.Modal().Width(width)

	return frame.Render(strings.Join(rows, "\n"))
}

func (p *Model) row(i, width int) string {
	style := lipgloss.NewStyle().Foreground(theme.Fg)

	if i == p.cursor {
		style = style.Background(theme.SelBg)
	}

	entry := p.matches[i]
	muted := style.Foreground(theme.Muted)
	check := muted.Render(p.checkColumn(entry))
	hint := muted.Render(entry.Hint + " ")
	label := ansi.Truncate(" "+entry.Label, width-lipgloss.Width(hint)-lipgloss.Width(check)-1, "…")
	gap := strings.Repeat(" ", max(1, width-lipgloss.Width(check)-lipgloss.Width(label)-lipgloss.Width(hint)))

	return style.Render(" ") + check + style.Render(strings.TrimPrefix(label, " ")+gap) + hint
}
