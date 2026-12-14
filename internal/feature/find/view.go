package find

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"

	"tie/internal/ui"
	"tie/internal/ui/icons"
	"tie/internal/ui/theme"
)

const (
	gap       = "   "
	arrowGap  = "  "
	noMatches = "No matches"
)

func (b *Model) View() string {
	width := b.Area.W
	current, total := b.position(b.query)

	text := fmt.Sprintf(" Find: %s█%s%s%s", b.query, gap, count(current, total), gap)
	previous, next := icons.UI().FindPrevious, icons.UI().FindNext
	start := lipgloss.Width(text)
	b.previous = ui.Span{Start: start, End: start + lipgloss.Width(previous)}
	b.next = ui.Span{Start: start + lipgloss.Width(previous+arrowGap), End: start + lipgloss.Width(previous+arrowGap+next)}

	return theme.Prompt.Width(width).MaxWidth(width).Render(text + previous + arrowGap + next)
}

func count(current, total int) string {
	switch {
	case total == 0:
		return noMatches
	case total == 1 && current == 0:
		return "1 match"
	case current == 0:
		return fmt.Sprintf("%d matches", total)
	}

	return fmt.Sprintf("%d of %d", current, total)
}
