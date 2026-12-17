package statusbar

import (
	"slices"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"tie/config"
	"tie/internal/ui"
	"tie/internal/ui/theme"
)

const padding = 1

type segment struct {
	Text      string
	Action    string
	Style     lipgloss.Style
	HoverIcon string
	Parts     []part
	// Reach limits the pointer and clicks to the first columns of Text, when set.
	Reach  int
	Shrink func(overflow int) segment
}

type part struct {
	Text string
	// Hovered replaces Text while the pointer is on the segment, when both are as wide.
	Hovered string
	Color   lipgloss.TerminalColor
	Link    bool
	Bold    bool
	Action  string
}

type source func() segment

type clickable struct {
	span   ui.Span
	action string
}

const noHover = -1

type bar struct {
	clickables []clickable
	hover      int
	hovering   bool
}

func (b *bar) Hover(x int) { b.hover, b.hovering = x, true }

func (b *bar) ClearHover() { b.hovering = false }

func dim() lipgloss.Style { return theme.StatusMuted.Foreground(theme.Muted) }

func plain(text string) segment {
	return segment{Text: text, Style: dim()}
}

func button(text, action string, style lipgloss.Style) segment {
	return segment{Text: text, Action: action, Style: style}
}

func (b *bar) View(width int, layout config.StatusBar, sources map[string]source) string {
	hover := noHover

	if b.hovering {
		hover = b.hover
	}

	segments := fit(resolve(layout, sources), layout, width)
	left, leftClickables := render(layout.Left, segments, padding, hover)
	left = theme.StatusMuted.Render(strings.Repeat(" ", padding)) + left
	unplaced, _ := render(layout.Right, segments, 0, noHover)
	rightWidth := lipgloss.Width(unplaced)
	right, rightClickables := render(layout.Right, segments, max(lipgloss.Width(left), width-rightWidth), hover)
	middle, middleClickables := b.center(layout.Center, segments, lipgloss.Width(left), width-rightWidth, hover)
	b.clickables = slices.Concat(leftClickables, middleClickables, rightClickables)

	return lipgloss.NewStyle().MaxWidth(width).Render(left + middle + right)
}

func (b *bar) center(names []string, segments map[string]segment, from, to, hover int) (string, []clickable) {
	unplaced, _ := render(names, segments, 0, noHover)
	width := lipgloss.Width(unplaced)
	gap := func(n int) string { return theme.StatusMuted.Render(strings.Repeat(" ", max(0, n))) }

	if width == 0 || to-from < width+2*groupGap {
		return gap(to - from), nil
	}

	x := min(max(from+groupGap, (from+to-width)/2), to-groupGap-width)
	middle, clickables := render(names, segments, x, hover)

	return gap(x-from) + middle + gap(to-x-width), clickables
}

func (m *Model) Anchor(action string) int {
	span, shown := m.bar.SpanOf(action)

	if !shown {
		return 0
	}

	return m.Area.X + span.Start
}

func (b *bar) SpanOf(action string) (ui.Span, bool) {
	for _, c := range b.clickables {
		if c.action == action {
			return c.span, true
		}
	}

	return ui.Span{}, false
}

func (b *bar) ActionAt(x int) string {
	for _, c := range b.clickables {
		if c.span.Contains(x) {
			return c.action
		}
	}

	return ""
}

func resolve(layout config.StatusBar, sources map[string]source) map[string]segment {
	segments := map[string]segment{}

	for _, name := range slices.Concat(layout.Left, layout.Center, layout.Right) {
		if source, known := sources[name]; known {
			segments[name] = source()
		}
	}

	return segments
}

func (p *Model) View() string { return p.bar.View(p.Area.W, p.cfg.Settings.StatusBar, p.sources) }
