package tabs

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"tie/internal/core/diag"
	"tie/internal/feature/editor"
	"tie/internal/ui"
	"tie/internal/ui/fade"
	"tie/internal/ui/icons"
	"tie/internal/ui/theme"
)

func (b *Model) render(width int) string {
	b.width = max(0, width)
	b.spans = make([]ui.Span, len(b.editors))
	var strip strings.Builder
	x := 0

	for i := range b.editors {
		label := b.edge(i-1, i) + b.label(i)
		b.spans[i] = ui.Span{Start: x, End: x + lipgloss.Width(label)}
		strip.WriteString(label)
		x = b.spans[i].End
	}

	strip.WriteString(b.edge(len(b.editors)-1, len(b.editors)))
	x += capWidth
	b.keepInView(x)

	for i := range b.spans {
		b.spans[i].Start -= b.offset
		b.spans[i].End -= b.offset
	}

	visible := ansi.Cut(strip.String(), b.offset, b.offset+b.width)
	visible += strings.Repeat(" ", max(0, b.width-lipgloss.Width(visible)))

	return fade.Edges(visible, b.width, b.offset > 0, b.offset+b.width < x)
}

func (b *Model) edge(before, after int) string {
	beforeFill, beforeFilled := b.fill(before)
	afterFill, afterFilled := b.fill(after)

	switch {
	case afterFilled && (after == b.active || !beforeFilled):
		return icons.Rounded("left", afterFill)
	case beforeFilled:
		return icons.Rounded("right", beforeFill)
	}

	return " "
}

func (b *Model) padding(i, neighbour int, edge string, style lipgloss.Style) string {
	fill, filled := b.fill(i)

	if filled && neighbour == b.active && i != b.active {
		return icons.Rounded(edge, fill)
	}

	return style.Render(pillPadding)
}

func (b *Model) keepInView(total int) {
	if b.follow && len(b.spans) > 0 {
		active := b.spans[b.active]
		b.offset = min(b.offset, active.Start)
		b.offset = max(b.offset, active.End+capWidth-b.width)
	}

	b.offset = max(0, min(b.offset, total-b.width))
}

// fill is the pill behind the active tab, and a fainter one behind a hovered tab.
func (b *Model) fill(i int) (lipgloss.Color, bool) {
	switch {
	case i < 0 || i >= len(b.editors):
		return "", false
	case i == b.active:
		return theme.TabFill, true
	case i == b.hover:
		return theme.TabHoverFill, true
	}

	return "", false
}

func (b *Model) label(i int) string {
	e := b.editors[i]
	path, dirty, _ := e.FileState()
	style := b.style(i).Italic(b.IsPreview(i))

	if bg, filled := b.fill(i); filled {
		style = style.Background(bg)
	}

	name := style.Render(filepath.Base(path)+ui.UnsavedMark(dirty)) + problems(e, style)

	return b.padding(i, i-1, "left", style) + b.iconOrClose(i, path, style) + style.Render(iconGap) + name + b.padding(i, i+1, "right", style)
}

func (b *Model) style(i int) lipgloss.Style {
	switch i {
	case b.active:
		return theme.TabActive
	case b.hover:
		return theme.TabHover
	default:
		return theme.Tab
	}
}

// iconOrClose turns the file icon into a close button while the tab is hovered.
func (b *Model) iconOrClose(i int, path string, style lipgloss.Style) string {
	glyph := icons.For(path, false, false).Glyph

	if i == b.hover {
		glyph = icons.UI().TabClose
	}

	return style.Width(closeAreaEnd - closeAreaStart).Render(glyph)
}

func (p *Model) View() string {
	trailing := p.trailing()

	return p.render(p.Area.W-lipgloss.Width(trailing)) + trailing
}

func problems(e *editor.Model, style lipgloss.Style) string {
	count := e.ProblemCount()
	var badge strings.Builder

	for _, severity := range diag.Problems() {
		if n := count.Of(severity); n > 0 {
			badge.WriteString(style.Foreground(ui.SeverityColor(severity)).Render(" " + ui.CountLabel(ui.SeverityGlyph(severity), fmt.Sprint(n))))
		}
	}

	if badge.Len() == 0 {
		return ""
	}

	return badge.String()
}
