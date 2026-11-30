package statusbar

import (
	"strings"

	"github.com/charmbracelet/lipgloss"

	"ide/config"
	"ide/internal/theme"
	"ide/internal/ui"
)

const padding = 1

type Segment struct {
	Text      string
	Action    string
	Style     lipgloss.Style
	HoverIcon string
}

type Source func() Segment

type clickable struct {
	span   ui.Span
	action string
}

const noHover = -1

type Bar struct {
	clickables []clickable
	hover      int
	hovering   bool
}

func (b *Bar) Hover(x int) { b.hover, b.hovering = x, true }

func (b *Bar) ClearHover() { b.hovering = false }

func Plain(text string) Segment {
	return Segment{Text: text, Style: theme.StatusMuted.Foreground(theme.Muted)}
}

func Clickable(text, action string, style lipgloss.Style) Segment {
	return Segment{Text: text, Action: action, Style: style}
}

func (b *Bar) View(width int, layout config.StatusBar, sources map[string]Source) string {
	hover := noHover
	if b.hovering {
		hover = b.hover
	}
	left, leftClickables := render(layout.Left, sources, padding, hover)
	left = theme.StatusMuted.Render(strings.Repeat(" ", padding)) + left
	unplaced, _ := render(layout.Right, sources, 0, noHover)
	rightWidth := lipgloss.Width(unplaced)
	right, rightClickables := render(layout.Right, sources, max(lipgloss.Width(left), width-rightWidth), hover)
	gap := theme.StatusMuted.Render(strings.Repeat(" ", max(0, width-lipgloss.Width(left)-rightWidth)))
	b.clickables = append(leftClickables, rightClickables...)
	return lipgloss.NewStyle().MaxWidth(width).Render(left + gap + right)
}

func (b *Bar) ActionAt(x int) string {
	for _, c := range b.clickables {
		if c.span.Contains(x) {
			return c.action
		}
	}
	return ""
}

func render(names []string, sources map[string]Source, x, hover int) (string, []clickable) {
	var out strings.Builder
	var clickables []clickable
	for _, name := range names {
		source, known := sources[name]
		if !known {
			continue
		}
		segment := source()
		if segment.Text == "" {
			continue
		}
		width := lipgloss.Width(segment.Style.Render(" " + segment.Text + " "))
		hovered := segment.Action != "" && hover >= x && hover < x+width
		rendered := segment.Style.Render(" ") + segment.Style.Underline(hovered).Render(segment.Text) + segment.Style.Render(" ")
		if hovered && segment.HoverIcon != "" {
			rendered += segment.Style.Render(segment.HoverIcon + " ")
			width = lipgloss.Width(rendered)
		}
		if segment.Action != "" {
			clickables = append(clickables, clickable{ui.Span{Start: x, End: x + width}, segment.Action})
		}
		out.WriteString(rendered)
		x += width
	}
	return out.String(), clickables
}
