package markdown

import (
	"strings"

	emojiast "github.com/yuin/goldmark-emoji/ast"
	"github.com/yuin/goldmark/ast"
	east "github.com/yuin/goldmark/extension/ast"

	"tie/internal/ui/theme"
)

func (d *document) inline(n ast.Node, s style) []atom {
	var out []atom
	var open []style

	for child := n.FirstChild(); child != nil; child = child.NextSibling() {
		switch c := child.(type) {
		case *ast.Text:
			out = append(out, words(string(c.Segment.Value(d.source)), s)...)

			switch {
			case c.HardLineBreak():
				out = append(out, atom{brk: true})
			case c.SoftLineBreak():
				out = append(out, atom{text: " ", style: s, space: true})
			}
		case *ast.String:
			out = append(out, words(string(c.Value), s)...)
		case *ast.CodeSpan:
			code := s
			code.code = true
			out = append(out, chip(words(d.plainText(c), code))...)
		case *ast.Emphasis:
			inner := s
			inner.italic, inner.bold = s.italic || c.Level == 1, s.bold || c.Level > 1
			out = append(out, d.inline(c, inner)...)
		case *east.Strikethrough:
			inner := s
			inner.strike = true
			out = append(out, d.inline(c, inner)...)
		case *ast.Link:
			inner := s
			inner.link = string(c.Destination)

			if _, picture := c.FirstChild().(*ast.Image); !picture {
				out = append(out, d.linkIcon(inner)...)
			}

			out = append(out, d.inline(c, inner)...)
		case *ast.AutoLink:
			inner, url := s, string(c.URL(d.source))

			if c.AutoLinkType == ast.AutoLinkEmail && !strings.HasPrefix(url, "mailto:") {
				url = "mailto:" + url
			}

			inner.link = url
			out = append(out, words(string(c.Label(d.source)), inner)...)
		case *ast.Image:
			out = append(out, d.imageAtom(string(c.Destination), d.plainText(c), s))
		case *ast.RawHTML:
			s, open, out = d.rawHTML(c, s, open, out)
		case *east.TaskCheckBox:
			box := taskOpen

			if c.IsChecked {
				box = taskDone
			}

			out = append(out, words(box, style{color: theme.Muted})...)
		case *emojiast.Emoji:
			out = append(out, atom{text: string(c.Value.Unicode), style: s})
		default:
			out = append(out, d.inline(c, s)...)
		}
	}

	return out
}

func (d *document) plainText(n ast.Node) string {
	var text strings.Builder

	for child := n.FirstChild(); child != nil; child = child.NextSibling() {
		switch c := child.(type) {
		case *ast.Text:
			text.Write(c.Segment.Value(d.source))
		case *ast.String:
			text.Write(c.Value)
		default:
			text.WriteString(d.plainText(c))
		}
	}

	return text.String()
}
