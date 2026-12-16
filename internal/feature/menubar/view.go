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
		label := b.title(i, title)
		b.areas[i] = ui.Span{Start: x, End: x + lipgloss.Width(label)}
		bar.WriteString(label)
		x += lipgloss.Width(label)
	}

	return bar.String()
}

// title draws an open menu's title as a rounded pill, like the active tab.
func (b *Model) title(i int, title string) string {
	pad := strings.Repeat(" ", TitlePadding)

	if i != b.open {
		return b.style(i).Render(pad + title + pad)
	}

	inner := theme.TabActive.Background(theme.TabFill).Render(pad[1:] + title + pad[1:])

	return icons.Rounded("left", theme.TabFill) + inner + icons.Rounded("right", theme.TabFill)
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
	case b.hover:
		return theme.TabHover
	}

	return theme.Tab
}

func (b *Model) paletteState() icons.ButtonState {
	switch paletteIndex {
	case b.open:
		return icons.ButtonActive
	case b.hover:
		return icons.ButtonHovered
	}

	return icons.ButtonIdle
}

func (b *Model) View() string {
	titles := b.titlesView()
	palette := icons.PaletteButton(b.paletteState())
	titleWidth, paletteWidth := lipgloss.Width(titles), lipgloss.Width(palette)
	start := max(titleWidth, b.Area.W-ui.EdgeMargin-paletteWidth)
	b.palette = ui.Span{Start: start, End: start + paletteWidth}
	row := titles + strings.Repeat(" ", start-titleWidth) + palette

	return row + strings.Repeat(" ", max(0, b.Area.W-lipgloss.Width(row)))
}

func (b *Model) MinWidth() int {
	return b.titleWidth() + buttonGap + lipgloss.Width(icons.PaletteButton(icons.ButtonIdle))
}
