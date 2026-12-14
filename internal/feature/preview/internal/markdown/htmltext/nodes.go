package htmltext

import (
	"fmt"
	"strings"

	"golang.org/x/net/html"
)

func Children(n *html.Node) []*html.Node {
	var out []*html.Node

	for c := n.FirstChild; c != nil; c = c.NextSibling {
		out = append(out, c)
	}

	return out
}

func Attr(n *html.Node, name string) string {
	for _, a := range n.Attr {
		if strings.EqualFold(a.Key, name) {
			return a.Val
		}
	}

	return ""
}

func List(n *html.Node) string {
	var items strings.Builder
	number := 1

	for _, li := range Children(n) {
		if li.Data != "li" {
			continue
		}

		marker := "-"

		if n.Data == "ol" {
			marker = fmt.Sprintf("%d.", number)
			number++
		}

		fmt.Fprintf(&items, "%s %s\n", marker, strings.TrimSpace(Inline(li)))
	}

	return items.String()
}
