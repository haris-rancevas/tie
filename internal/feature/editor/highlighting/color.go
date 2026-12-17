package highlighting

import (
	"math"

	"github.com/alecthomas/chroma/v2"
	"github.com/charmbracelet/lipgloss"
)

func (h *Highlighter) colorize(text string, lineCount, ver int) coloring {
	c := coloring{ver: ver, palette: []lipgloss.Color{""}, shades: make([][]uint8, lineCount+1)}
	shadeOf := map[chroma.TokenType]uint8{}
	row := 0

	for _, tok := range h.tokens(text) {
		shade, known := shadeOf[tok.Type]

		if !known {
			shade = c.add(h.tokenColor(tok.Type))
			shadeOf[tok.Type] = shade
		}

		for _, r := range tok.Value {
			if r == '\n' {
				row++
				continue
			}

			c.shades[row] = append(c.shades[row], shade)
		}
	}

	c.shades = c.shades[:lineCount]

	return c
}

func (c *coloring) add(color lipgloss.Color) uint8 {
	if color == "" || len(c.palette) > math.MaxUint8 {
		return 0
	}

	c.palette = append(c.palette, color)

	return uint8(len(c.palette) - 1)
}

func (h *Highlighter) tokenColor(t chroma.TokenType) lipgloss.Color {
	entry := h.style.Get(t)

	if !entry.Colour.IsSet() {
		return ""
	}

	return lipgloss.Color(entry.Colour.String())
}

func (h *Highlighter) Color(row, col int) lipgloss.Color {
	if row < len(h.colors.shades) && col < len(h.colors.shades[row]) {
		return h.colors.palette[h.colors.shades[row][col]]
	}

	return ""
}

func (h *Highlighter) Version() int { return h.colors.ver }

func (h *Highlighter) Language() string {
	if h.lexer == nil {
		return "plaintext"
	}

	return h.lexer.Config().Name
}
