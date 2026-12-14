package markdown

import (
	"strings"

	"github.com/yuin/goldmark/ast"

	"tie/internal/feature/preview/internal/markdown/badge"
)

func (d *document) rawHTML(n *ast.RawHTML, s style, open []style, out []atom) (style, []style, []atom) {
	var raw strings.Builder

	for i := 0; i < n.Segments.Len(); i++ {
		segment := n.Segments.At(i)
		raw.Write(segment.Value(d.source))
	}

	match := htmlTag.FindStringSubmatch(strings.TrimSpace(raw.String()))

	if match == nil {
		return s, open, out
	}

	closing, name, attrs := match[1] == "/", strings.ToLower(match[2]), attributes(match[3])

	switch {
	case name == "br":
		return s, open, append(out, atom{brk: true})
	case name == "img":
		return s, open, append(out, imageAtom(attrs["src"], attrs["alt"], s))
	case closing:
		if len(open) > 0 {
			return open[len(open)-1], open[:len(open)-1], out
		}

		return s, open, out
	}

	inner := s

	switch name {
	case "b", "strong":
		inner.bold = true
	case "i", "em":
		inner.italic = true
	case "s", "del", "strike":
		inner.strike = true
	case "kbd", "code":
		inner.code = true
	case "a":
		inner.link = attrs["href"]
	}

	return inner, append(open, s), out
}

func attributes(raw string) map[string]string {
	attrs := map[string]string{}

	for _, m := range htmlAttr.FindAllStringSubmatch(raw, -1) {
		attrs[strings.ToLower(m[1])] = m[2]
	}

	return attrs
}

func imageAtom(src, alt string, s style) atom {
	return atom{text: alt, styled: badge.Render(src, alt), style: s}
}
