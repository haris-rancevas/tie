package markdown

import (
	"fmt"
	"strings"

	"golang.org/x/net/html"

	"tie/internal/feature/preview/internal/markdown/htmltext"
)

func (d *document) details(n *html.Node, width int) []line {
	var rest []*html.Node
	var summary string

	for _, c := range htmltext.Children(n) {
		if c.Type == html.ElementNode && c.Data == "summary" {
			summary = "**" + strings.TrimSpace(htmltext.Inline(c)) + "**"
			continue
		}

		rest = append(rest, c)
	}

	return joinBlocks(d.markdown(summary, width), d.htmlNodes(rest, width))
}

func (d *document) picture(n *html.Node, width int) []line {
	var target, alt string

	for _, c := range htmltext.Children(n) {
		switch {
		case c.Data == "source" && darkScheme.MatchString(htmltext.Attr(c, "media")):
			if sources := strings.Fields(htmltext.Attr(c, "srcset")); len(sources) > 0 {
				target = sources[0]
			}
		case c.Data == "img":
			alt = htmltext.Attr(c, "alt")

			if target == "" {
				target = htmltext.Attr(c, "src")
			}
		}
	}

	if picture, ok := d.drawImage(target, width); ok {
		return picture
	}

	return d.markdown(fmt.Sprintf("![%s](<%s>)", alt, target), width)
}

func (d *document) htmlTable(n *html.Node, width int) []line {
	var rows [][]*html.Node
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		for _, c := range htmltext.Children(n) {
			if c.Type != html.ElementNode {
				continue
			}

			if c.Data == "tr" {
				var cells []*html.Node

				for _, td := range htmltext.Children(c) {
					if td.Data == "td" || td.Data == "th" {
						cells = append(cells, td)
					}
				}

				rows = append(rows, cells)
				continue
			}

			walk(c)
		}
	}

	walk(n)

	if len(rows) == 0 || len(rows[0]) == 0 {
		return nil
	}

	columns := len(rows[0])
	cellWidth := max(1, (width-(columns+1)-2*cellPadding*columns)/columns)
	widths := make([]int, columns)

	for i := range widths {
		widths[i] = cellWidth
	}

	laidOut := make([][]cell, len(rows))

	for r, cells := range rows {
		for _, td := range cells {
			laidOut[r] = append(laidOut[r], cell{lines: d.htmlNodes(htmltext.Children(td), cellWidth)})
		}
	}

	return grid(laidOut, widths, func(int) bool { return true })
}
