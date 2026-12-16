package markdown

import (
	"strings"

	"github.com/charmbracelet/lipgloss"

	"tie/internal/feature/preview/internal/markdown/syntax"
	"tie/internal/ui/icons"
	"tie/internal/ui/theme"
)

const (
	panelPadding  = 3
	minPanelInner = 4
	styleReset    = "\x1b[0m"
)

func (d *document) codeBox(code, language string, width int) []line {
	inner := max(minPanelInner, width-2*panelPadding)
	var body []line

	for _, l := range syntax.Highlight(code, language, d.opts.SyntaxTheme) {
		body = append(body, line{text: l})
	}

	label := lipgloss.NewStyle().Foreground(theme.Muted).Render(language)
	icon := icons.UI().Copy

	if d.opts.Copied != "" && d.opts.Copied == strings.TrimSuffix(code, "\n") {
		icon = icons.UI().Copied
	}

	button := lipgloss.NewStyle().Foreground(theme.Muted).Render(icon)
	gap := max(1, inner-lipgloss.Width(label)-lipgloss.Width(button))
	header := line{
		text:  panelRow(label+strings.Repeat(" ", gap)+button, inner, "", ""),
		spots: []spot{{from: panelPadding + lipgloss.Width(label) + gap, to: panelPadding + inner, target: strings.TrimSuffix(code, "\n"), copy: true}},
	}

	out := []line{{text: panelRow("", inner, "topLeft", "topRight")}, header, {text: panelRow("", inner, "", "")}}

	for _, l := range hardWrap(body, inner) {
		out = append(out, line{text: panelRow(l.text, inner, "", "")})
	}

	return append(out, line{text: panelRow("", inner, "bottomLeft", "bottomRight")})
}

func panelRow(text string, inner int, leftCorner, rightCorner string) string {
	pad := strings.Repeat(" ", panelPadding-1)
	row := pad + text + strings.Repeat(" ", max(0, inner-lipgloss.Width(text))) + pad
	background := lipgloss.NewStyle().Background(theme.Border).Render(" ")
	start, _, _ := strings.Cut(background, " ")

	return panelEdge(leftCorner) + start + strings.ReplaceAll(row, styleReset, styleReset+start) + styleReset + panelEdge(rightCorner)
}

func panelEdge(corner string) string {
	if corner == "" {
		return lipgloss.NewStyle().Background(theme.Border).Render(" ")
	}

	return icons.Rounded(corner, theme.Border)
}
