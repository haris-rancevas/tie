package markdown

import (
	"strings"

	"github.com/charmbracelet/lipgloss"

	"tie/internal/feature/preview/internal/markdown/syntax"
	"tie/internal/ui/icons"
	"tie/internal/ui/theme"
)

const (
	boxPadding  = 1
	minBoxInner = 4
)

func (d *document) codeBox(code, language string, width int) []line {
	inner := max(minBoxInner, width-2-2*boxPadding)
	var body []line

	for _, l := range syntax.Highlight(code, language, d.opts.SyntaxTheme) {
		body = append(body, line{text: l})
	}

	body = hardWrap(body, inner)
	border := lipgloss.NewStyle().Foreground(theme.Border)
	button := " " + icons.UI().Copy + " "
	fill := inner + 2*boxPadding - lipgloss.Width(button)
	top := line{
		text:  border.Render("╭"+strings.Repeat("─", fill)) + lipgloss.NewStyle().Foreground(theme.Muted).Render(button) + border.Render("╮"),
		spots: []spot{{from: 1 + fill, to: 1 + fill + lipgloss.Width(button), target: strings.TrimSuffix(code, "\n"), copy: true}},
	}

	out := []line{top}
	pad := strings.Repeat(" ", boxPadding)

	for _, l := range body {
		out = append(out, line{text: border.Render("│") + pad + l.text + strings.Repeat(" ", max(0, inner-l.width())) + pad + border.Render("│")})
	}

	return append(out, line{text: border.Render("╰" + strings.Repeat("─", inner+2*boxPadding) + "╯")})
}
