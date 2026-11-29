package editor

import (
	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
	"github.com/charmbracelet/lipgloss"
)

type highlighter struct {
	style  *chroma.Style
	lexer  chroma.Lexer
	colors [][]lipgloss.Color
	ver    int
}

func newHighlighter(path, styleName string) *highlighter {
	h := &highlighter{ver: -1, style: styles.Get(styleName)}
	if l := lexers.Match(path); l != nil {
		h.lexer = chroma.Coalesce(l)
	}
	return h
}

func (h *highlighter) update(lines [][]rune, text string, ver int) {
	if h.lexer == nil || h.ver == ver {
		return
	}
	h.ver = ver
	h.colors = h.colorize(h.tokens(text), len(lines))
}

func (h *highlighter) tokens(text string) []chroma.Token {
	it, err := h.lexer.Tokenise(nil, text)
	if err != nil {
		return nil
	}
	return it.Tokens()
}

func (h *highlighter) colorize(tokens []chroma.Token, lineCount int) [][]lipgloss.Color {
	colors := make([][]lipgloss.Color, lineCount+1)
	row := 0
	for _, tok := range tokens {
		color := h.tokenColor(tok.Type)
		for _, r := range tok.Value {
			if r == '\n' {
				row++
				continue
			}
			colors[row] = append(colors[row], color)
		}
	}
	return colors[:lineCount]
}

func (h *highlighter) tokenColor(t chroma.TokenType) lipgloss.Color {
	entry := h.style.Get(t)
	if !entry.Colour.IsSet() {
		return ""
	}
	return lipgloss.Color(entry.Colour.String())
}

func (h *highlighter) color(row, col int) lipgloss.Color {
	if row < len(h.colors) && col < len(h.colors[row]) {
		return h.colors[row][col]
	}
	return ""
}

func (h *highlighter) language() string {
	if h.lexer == nil {
		return "plaintext"
	}
	return h.lexer.Config().Name
}
