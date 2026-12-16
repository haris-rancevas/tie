package markdown

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/yuin/goldmark/ast"

	"tie/internal/ui/icons"
	"tie/internal/ui/theme"
)

func (d *document) list(n *ast.List, width int) []line {
	markerWidth := lipgloss.Width(bullets[0])

	if n.IsOrdered() {
		markerWidth = len(fmt.Sprint(n.Start+n.ChildCount()-1)) + 1
	}

	var out []line
	number := n.Start

	for item := n.FirstChild(); item != nil; item = item.NextSibling() {
		marker := bullets[d.depth%len(bullets)]

		if n.IsOrdered() {
			marker = fmt.Sprintf("%*d.", markerWidth-1, number)
			number++
		}

		d.depth++
		body := d.blocks(item, width-markerWidth-markerGap, n.IsTight)
		d.depth--

		if len(body) == 0 {
			body = []line{{}}
		}

		if len(out) > 0 && !n.IsTight {
			out = append(out, line{})
		}

		lead := lipgloss.NewStyle().Foreground(theme.Muted).Render(marker) + strings.Repeat(" ", markerGap)
		out = append(out, prefix(body, lead, strings.Repeat(" ", markerWidth+markerGap))...)
	}

	return out
}

func (d *document) quote(n *ast.Blockquote, width int) []line {
	if kind, ok := d.takeAlertTitle(n); ok {
		color := lipgloss.NewStyle().Foreground(lipgloss.Color(alertColors[kind]))
		bar := color.Render(alertBar) + " "
		heading := color.Bold(true).Render(strings.ToUpper(kind[:1]) + kind[1:])

		if icon := icons.Alert(kind, lipgloss.Color(alertColors[kind])); icon != "" {
			heading = icon + " " + heading
		}

		title := line{text: bar + heading}

		return append([]line{title, {text: color.Render(alertBar)}}, prefix(d.blocks(n, width-lipgloss.Width(bar), false), bar, bar)...)
	}

	bar := lipgloss.NewStyle().Foreground(theme.Border).Render(quoteBar)

	return prefix(d.blocks(n, width-lipgloss.Width(bar), false), bar, bar)
}

func (d *document) takeAlertTitle(n *ast.Blockquote) (string, bool) {
	first, ok := n.FirstChild().(*ast.Paragraph)

	if !ok || first.Lines().Len() == 0 {
		return "", false
	}

	segment := first.Lines().At(0)
	match := alertStart.FindStringSubmatch(strings.TrimSpace(string(segment.Value(d.source))))

	if match == nil {
		return "", false
	}

	for child := first.FirstChild(); child != nil; {
		next := child.NextSibling()
		first.RemoveChild(first, child)

		if t, ok := child.(*ast.Text); ok && (t.SoftLineBreak() || t.HardLineBreak()) {
			break
		}

		child = next
	}

	if first.FirstChild() == nil {
		n.RemoveChild(n, first)
	}

	return strings.ToLower(match[1]), true
}
