package htmltext

import (
	"regexp"
	"strings"

	"golang.org/x/net/html"
)

var (
	markdownSpecial   = strings.NewReplacer(`\`, `\\`, "*", `\*`, "_", `\_`, "[", `\[`, "]", `\]`, "`", "\\`", "<", `\<`, "#", `\#`)
	collapsibleSpaces = regexp.MustCompile(`\s+`)
)

func Text(n *html.Node) string {
	if n.Type == html.TextNode {
		return n.Data
	}

	var text strings.Builder

	for _, c := range Children(n) {
		text.WriteString(Text(c))
	}

	return text.String()
}

func Inline(n *html.Node) string {
	if n.Type == html.TextNode {
		return markdownSpecial.Replace(collapsibleSpaces.ReplaceAllString(n.Data, " "))
	}

	if n.Type != html.ElementNode {
		return ""
	}

	var inner strings.Builder

	for _, c := range Children(n) {
		inner.WriteString(Inline(c))
	}

	content := inner.String()

	switch n.Data {
	case "a":
		if strings.TrimSpace(content) == "" {
			return ""
		}

		return "[" + content + "](<" + Attr(n, "href") + ">)"
	case "img":
		return "![" + markdownSpecial.Replace(Attr(n, "alt")) + "](<" + Attr(n, "src") + ">)"
	case "kbd", "code":
		return "`" + Text(n) + "`"
	case "b", "strong":
		return wrapNonEmpty("**", content)
	case "i", "em":
		return wrapNonEmpty("*", content)
	case "s", "del", "strike":
		return wrapNonEmpty("~~", content)
	case "br":
		return "\\\n"
	case "source":
		return ""
	}

	return content
}

func wrapNonEmpty(mark, content string) string {
	if strings.TrimSpace(content) == "" {
		return content
	}

	return mark + strings.TrimSpace(content) + mark
}
