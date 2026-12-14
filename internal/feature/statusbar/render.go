package statusbar

import (
	"slices"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"tie/internal/ui"
	"tie/internal/ui/icons"
)

func (s segment) button() bool {
	return s.Action != "" || slices.ContainsFunc(s.Parts, func(p part) bool { return p.Action != "" })
}

func (s segment) render(x, hover int) string {
	width := lipgloss.Width(s.Style.Render(" " + s.Text + " "))
	hovered := s.button() && hover >= x && hover < x+width
	rendered := s.Style.Render(" ") + s.body(x+padding, hover, hovered) + s.Style.Render(" ")

	if hovered && s.HoverIcon != "" {
		rendered += dim().Render(s.HoverIcon + " ")
	}

	return rendered
}

func (s segment) body(x, hover int, hovered bool) string {
	if len(s.Parts) == 0 {
		return s.Style.Underline(hovered).Render(s.Text)
	}

	underlineAll := !slices.ContainsFunc(s.Parts, func(p part) bool { return p.Link || p.Action != "" })
	var out strings.Builder

	for _, p := range s.Parts {
		width := lipgloss.Width(p.Text)
		onPart := hover >= x && hover < x+width
		underline := hovered && (underlineAll || p.Link) || p.Action != "" && onPart
		style := s.Style.Underline(underline).Bold(p.Bold)

		if p.Color != nil {
			style = style.Foreground(p.Color)
		}

		text := p.Text

		if hovered && p.HoverText != "" {
			text = p.HoverText
		}

		out.WriteString(style.Render(text))
		x += width
	}

	return out.String()
}

func (s segment) clickables(x, width int) []clickable {
	if s.Action != "" {
		return []clickable{{ui.Span{Start: x, End: x + width}, s.Action}}
	}

	var found []clickable
	x += padding

	for _, p := range s.Parts {
		partWidth := lipgloss.Width(p.Text)

		if p.Action != "" {
			found = append(found, clickable{ui.Span{Start: x, End: x + partWidth}, p.Action})
		}

		x += partWidth
	}

	return found
}

func render(names []string, segments map[string]segment, x, hover int) (string, []clickable) {
	var out strings.Builder
	var clickables []clickable

	for _, name := range names {
		item := segments[name]

		if item.Text == "" {
			continue
		}

		if out.Len() > 0 {
			separator := dim().Render(icons.UI().Separator)
			out.WriteString(separator)
			x += lipgloss.Width(separator)
		}

		rendered := item.render(x, hover)
		width := lipgloss.Width(rendered)
		clickables = append(clickables, item.clickables(x, width)...)
		out.WriteString(rendered)
		x += width
	}

	return out.String(), clickables
}
