package markdown

import (
	"github.com/charmbracelet/lipgloss"
	"github.com/yuin/goldmark"
	emoji "github.com/yuin/goldmark-emoji"
	"github.com/yuin/goldmark/extension"
	gtext "github.com/yuin/goldmark/text"

	"tie/internal/feature/preview/internal/markdown/syntax"
)

const Margin = 2

type Hotspot struct {
	Row, From, To int
	Target        string
}

type Doc struct {
	Lines  []string
	Links  []Hotspot
	Copies []Hotspot
	Images []string
}

type Options struct {
	Width       int
	SyntaxTheme string
	Image       func(target string, width int) ([]string, bool)
}

var parser = goldmark.New(goldmark.WithExtensions(extension.GFM, emoji.Emoji)).Parser()

func Render(source string, o Options) Doc {
	r := &renderer{opts: o, images: &[]string{}}
	lines := shift(r.markdown(source, max(1, o.Width-2*Margin)), Margin)

	return collect(lines, *r.images)
}

func Code(code, language, syntaxTheme string, width int) []string {
	var lines []line

	for _, l := range syntax.Highlight(code, language, syntaxTheme) {
		lines = append(lines, line{text: l})
	}

	return collect(shift(hardWrap(lines, max(1, width-2*Margin)), Margin), nil).Lines
}

type spot struct {
	from, to int
	target   string
	copy     bool
}

type line struct {
	text  string
	spots []spot
}

func (l line) width() int { return lipgloss.Width(l.text) }

type renderer struct {
	opts   Options
	images *[]string
	depth  int
}

func (r *renderer) markdown(source string, width int) []line {
	src := []byte(source)
	sub := &renderer{opts: r.opts, images: r.images, depth: r.depth}

	return (&document{renderer: sub, source: src}).blocks(parser.Parse(gtext.NewReader(src)), width, false)
}

func collect(lines []line, images []string) Doc {
	doc := Doc{Images: images}

	for row, l := range lines {
		doc.Lines = append(doc.Lines, l.text)

		for _, s := range l.spots {
			hotspot := Hotspot{Row: row, From: s.from, To: s.to, Target: s.target}

			if s.copy {
				doc.Copies = append(doc.Copies, hotspot)
			} else {
				doc.Links = append(doc.Links, hotspot)
			}
		}
	}

	return doc
}
