package markdown

import (
	"regexp"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/yuin/goldmark/ast"
	east "github.com/yuin/goldmark/extension/ast"

	"tie/internal/ui/theme"
)

const (
	ruleGlyph    = "─"
	quoteBar     = "│ "
	alertBar     = "▎"
	markerGap    = 1
	sectionLevel = 2
)

var (
	bullets     = []string{"•", "◦", "▪"}
	alertStart  = regexp.MustCompile(`(?i)^\[!(note|tip|important|warning|caution)\]\s*$`)
	alertColors = map[string]string{"note": "#4493f8", "tip": "#3fb950", "important": "#ab7df8", "warning": "#d29922", "caution": "#f85149"}
)

type document struct {
	*renderer
	source []byte
}

func (d *document) blocks(parent ast.Node, width int, tight bool) []line {
	var out []line

	for child := parent.FirstChild(); child != nil; child = child.NextSibling() {
		block := d.block(child, width)

		if len(block) == 0 {
			continue
		}

		if len(out) > 0 && !tight {
			out = append(out, line{})
		}

		out = append(out, block...)
	}

	return out
}

func (d *document) block(n ast.Node, width int) []line {
	switch n := n.(type) {
	case *ast.Paragraph, *ast.TextBlock:
		if images := d.imageBlock(n, width); images != nil {
			return images
		}

		return wrap(d.inline(n, style{}), width)
	case *ast.Heading:
		return d.heading(n, width)
	case *ast.ThematicBreak:
		return []line{rule(width)}
	case *ast.FencedCodeBlock:
		return d.codeBox(d.lines(n), string(n.Language(d.source)), width)
	case *ast.CodeBlock:
		return d.codeBox(d.lines(n), "", width)
	case *ast.Blockquote:
		return d.quote(n, width)
	case *ast.List:
		return d.list(n, width)
	case *ast.HTMLBlock:
		raw := d.lines(n)

		if n.HasClosure() {
			raw += string(n.ClosureLine.Value(d.source))
		}

		return d.html(raw, width)
	case *east.Table:
		return d.table(n, width)
	}

	return d.blocks(n, width, false)
}

func (d *document) lines(n ast.Node) string {
	var text strings.Builder

	for i := 0; i < n.Lines().Len(); i++ {
		segment := n.Lines().At(i)
		text.Write(segment.Value(d.source))
	}

	return text.String()
}

func rule(width int) line {
	return line{text: lipgloss.NewStyle().Foreground(theme.Border).Render(strings.Repeat(ruleGlyph, width))}
}

func (d *document) heading(n *ast.Heading, width int) []line {
	s := style{bold: true, color: theme.Fg}

	switch {
	case n.Level == 1:
		s.color = theme.Accent
	case n.Level > 4:
		s.color = theme.Muted
	}

	out := wrap(d.inline(n, s), width)

	if n.Level <= sectionLevel {
		out = append(out, rule(width))
	}

	return out
}
