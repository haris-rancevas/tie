package menubar

import (
	"strings"

	"github.com/charmbracelet/lipgloss"

	"tie/internal/ui"
	"tie/internal/ui/icons"
	"tie/internal/ui/theme"
)

func (b *Model) titlesView() string {
	var bar strings.Builder
	b.areas = make([]ui.Span, len(b.titles))
	x := Padding
	bar.WriteString(strings.Repeat(" ", Padding))

	for i, title := range b.titles {
		pad := strings.Repeat(" ", TitlePadding)
		label := b.style(i).Render(pad + title + pad)
		b.areas[i] = ui.Span{Start: x, End: x + lipgloss.Width(label)}
		bar.WriteString(label)
		x += lipgloss.Width(label)
	}

	return bar.String()
}

func (b *Model) titleWidth() int {
	width := Padding

	for _, title := range b.titles {
		width += lipgloss.Width(title) + 2*TitlePadding
	}

	return width
}

func (b *Model) style(i int) lipgloss.Style {
	switch i {
	case b.open:
		return theme.TreeSel
	case b.hover:
		return theme.TabHover
	}

	return theme.Tab
}

func (b *Model) View() string {
	titles := b.titlesView()
	palette := icons.PaletteButton(b.style(paletteIndex))
	titleWidth, paletteWidth := lipgloss.Width(titles), lipgloss.Width(palette)
	start := max(titleWidth, b.Area.W-ui.EdgeMargin-paletteWidth)
	b.palette = ui.Span{Start: start, End: start + paletteWidth}
	row := titles + strings.Repeat(" ", start-titleWidth) + palette

	return row + strings.Repeat(" ", max(0, b.Area.W-lipgloss.Width(row)))
}

func (b *Model) MinWidth() int { return b.titleWidth() + buttonGap + buttonWidth }
