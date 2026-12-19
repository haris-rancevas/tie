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
		mark = icons.UI().CheckboxOn
	case entry.Toggle:
		mark = icons.UI().CheckboxOff
	}

	return mark + strings.Repeat(" ", checkWidth-lipgloss.Width(mark))
}

// listHeight leaves out the frame, the search row and the rule under it.
func (p *Model) listHeight() int { return max(1, p.h-4-p.hintRows()) }

func (p *Model) hintRows() int {
	if p.input.Value() == "" {
		return hintRows
	}

	return gapRows
}

func (p *Model) firstVisible() int { return max(0, p.cursor-p.listHeight()+1) }

func (p *Model) visibleCount() int { return min(p.listHeight(), len(p.matches)-p.firstVisible()) }

func (p *Model) View() string {
	width := max(10, p.w-2)
	// The frame's top edge hugs the top of its row, so the rule under the input hugs the bottom of its own.
	rule := lipgloss.NewStyle().Foreground(theme.MenuDivider).Render(strings.Repeat(theme.PopupBorder.Bottom, width))
	rows := []string{p.inputRow(), rule}

	if p.input.Value() == "" {
		rows = append(rows, muted(ansi.Truncate(textInset+hints(), width, "…")), "")
	} else {
		rows = append(rows, "")
	}

	p.rowsTop = p.y + 1 + len(rows)
	start := p.firstVisible()

	for i := start; i < start+p.visibleCount(); i++ {
		rows = append(rows, p.row(i, width))
	}

	if len(p.matches) == 0 {
		rows = append(rows, muted(textInset+p.emptyMessage()))
	}

	frame := lipgloss.NewStyle().Border(theme.PopupBorder).BorderForeground(theme.MenuBorder).Width(width)

	return frame.Render(strings.Join(rows, "\n"))
}

// inputRow starts with the palette's own icon, then the query, one column in.
func (p *Model) inputRow() string {
	icon := icons.PaletteIcon()

	if icon != "" {
		icon += " "
	}

	return listInset + icon + p.input.View()
}

func muted(text string) string { return lipgloss.NewStyle().Foreground(theme.Muted).Render(text) }

// row is one result, inset from the frame, drawn as a rounded pill while chosen.
func (p *Model) row(i, width int) string {
	style := lipgloss.NewStyle().Foreground(theme.Fg)
	left, right := " ", " "

	if i == p.cursor {
		style = style.Background(theme.MenuHighlight)
		left, right = icons.Rounded("left", theme.MenuHighlight), icons.Rounded("right", theme.MenuHighlight)
	}

	entry := p.matches[i]
	hintStyle := style.Foreground(theme.Muted)
	lead := style.Render(" ") + hintStyle.Render(p.checkColumn(entry)) + entryIcon(entry, style)
	hint := hintStyle.Render(entry.Hint + " ")
	inner := width - 2*len(listInset) - lipgloss.Width(left) - lipgloss.Width(right)
	label := ansi.Truncate(entry.Label, inner-lipgloss.Width(lead)-lipgloss.Width(hint)-1, "…")
	gap := strings.Repeat(" ", max(1, inner-lipgloss.Width(lead)-lipgloss.Width(label)-lipgloss.Width(hint)))

	return listInset + left + lead + style.Render(label+gap) + hint + right + listInset
}

func entryIcon(entry Entry, style lipgloss.Style) string {
	path := entry.Path + entry.Buffer

	if path == "" {
		return ""
	}

	icon := icons.For(path, false, false)

	return icon.Prefix(style.GetBackground())
}

const (
	// T3 insets the list 8px from the frame and the text 8px into each row.
	listInset = " "
	textInset = "  "
	// The mode hints and a blank row that keeps them apart from the results.
	hintRows = 2
	// The blank row that keeps the results apart from the rule once there is a query.
	gapRows = 1
)
