package markdown

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/yuin/goldmark/ast"

	"tie/internal/feature/preview/internal/markdown/badge"
	"tie/internal/ui/theme"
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
		return s, open, append(out, d.imageAtom(attrs["src"], attrs["alt"], s))
	case closing:
		if (name == "kbd" || name == "code") && s.chipFrom > 0 {
			out = append(out[:s.chipFrom-1], chip(out[s.chipFrom-1:])...)
		}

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
		inner.code, inner.chipFrom = true, len(out)+1
	case "a":
		inner.link = attrs["href"]

		if !d.wrapsImage(n) {
			out = append(out, d.linkIcon(inner)...)
		}
	}

	return inner, append(open, s), out
}

func (d *document) wrapsImage(link *ast.RawHTML) bool {
	next, ok := link.NextSibling().(*ast.RawHTML)

	if !ok || next.Segments.Len() == 0 {
		return false
	}

	tag := next.Segments.At(0)

	return strings.HasPrefix(strings.ToLower(string(tag.Value(d.source))), "<img")
}

func attributes(raw string) map[string]string {
	attrs := map[string]string{}

	for _, m := range htmlAttr.FindAllStringSubmatch(raw, -1) {
		attrs[strings.ToLower(m[1])] = m[2]
	}

	return attrs
}

const unknownPage = lipgloss.Color("#000000")

func (d *document) imageAtom(src, alt string, s style) atom {
	drawn := badge.Render(src, alt)

	if s.link != "" {
		d.faded[s.link] = append(d.faded[s.link], Swap{drawn, badge.Faded(src, alt, page())})
	}

	return atom{text: alt, styled: drawn, style: s, badge: true}
}

// The terminal's own background is unknown when the theme leaves it empty, and the panel colour sits close to it.
func page() lipgloss.Color {
	if theme.Bg != "" {
		return theme.Bg
	}

	if theme.PanelBg != "" {
		return theme.PanelBg
	}

	return unknownPage
}
