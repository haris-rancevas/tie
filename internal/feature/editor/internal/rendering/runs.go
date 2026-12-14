package rendering

import (
	"strings"
)

type Runs struct {
	out, run strings.Builder
	style    Cell
	Width    int
}

func (r *Runs) Add(c Cell, text string, width int) {
	if c != r.style {
		r.flush()
		r.style = c
	}

	r.run.WriteString(text)
	r.Width += width
}

func (r *Runs) flush() {
	r.out.WriteString(r.style.style().Render(r.run.String()))
	r.run.Reset()
}

func (r *Runs) String() string {
	r.flush()

	return r.out.String()
}

func Glyph(r rune, width int, underCursor bool) string {
	switch {
	case r == '\t':
		return strings.Repeat(" ", width)
	case r == '\r' && underCursor:
		return " "
	case r == '\r':
		return ""
	default:
		return string(r)
	}
}
