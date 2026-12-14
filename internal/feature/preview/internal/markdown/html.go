package markdown

import (
	"regexp"
	"strings"

	"golang.org/x/net/html"
	htmlatom "golang.org/x/net/html/atom"

	"tie/internal/feature/preview/internal/markdown/htmltext"
)

var (
	blockTags  = map[string]bool{"p": true, "div": true, "center": true, "section": true, "table": true, "picture": true, "ul": true, "ol": true, "details": true, "hr": true, "pre": true, "blockquote": true, "h1": true, "h2": true, "h3": true, "h4": true, "h5": true, "h6": true}
	darkScheme = regexp.MustCompile(`prefers-color-scheme:\s*dark`)
)

func (d *document) html(raw string, width int) []line {
	nodes, err := html.ParseFragment(strings.NewReader(raw), &html.Node{Type: html.ElementNode, Data: "body", DataAtom: htmlatom.Body})

	if err != nil {
		return nil
	}

	return d.htmlNodes(nodes, width)
}

func (d *document) htmlNodes(nodes []*html.Node, width int) []line {
	var blocks [][]line
	var inline strings.Builder
	flush := func() {
		if strings.TrimSpace(inline.String()) != "" {
			blocks = append(blocks, d.markdown(inline.String(), width))
		}

		inline.Reset()
	}

	for _, n := range nodes {
		if n.Type == html.ElementNode && blockTags[n.Data] {
			flush()
			blocks = append(blocks, d.htmlBlock(n, width))
			continue
		}

		inline.WriteString(htmltext.Inline(n))
	}

	flush()

	return joinBlocks(blocks...)
}

func (d *document) htmlBlock(n *html.Node, width int) []line {
	switch n.Data {
	case "h1", "h2", "h3", "h4", "h5", "h6":
		return d.markdown(strings.Repeat("#", int(n.Data[1]-'0'))+" "+htmltext.Inline(n), width)
	case "table":
		return d.htmlTable(n, width)
	case "picture":
		return d.picture(n, width)
	case "hr":
		return []line{rule(width)}
	case "pre":
		return d.codeBox(htmltext.Text(n), "", width)
	case "ul", "ol":
		return d.markdown(htmltext.List(n), width)
	case "details":
		return d.details(n, width)
	}

	inner := d.htmlNodes(htmltext.Children(n), width)

	if n.Data == "center" || strings.EqualFold(htmltext.Attr(n, "align"), "center") {
		return centered(inner, width)
	}

	return inner
}
