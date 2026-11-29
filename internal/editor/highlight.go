package editor

import (
	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
	"github.com/charmbracelet/lipgloss"

	"ide/internal/theme"
)

var syntaxStyle = styles.Get(theme.SyntaxStyle)

// highlighter caches one foreground color per rune, rebuilt when the buffer version changes.
type highlighter struct {
	lexer  chroma.Lexer
	colors [][]lipgloss.Color
	ver    int
}

func newHighlighter(path string) *highlighter {
	h := &highlighter{ver: -1}
	if l := lexers.Match(path); l != nil {
		h.lexer = chroma.Coalesce(l)
	}
	return h
}

// shortcut: re-tokenizes the whole file after every edit; fine for normal source
// files, switch to incremental (per-region) highlighting if large files lag.
func (h *highlighter) update(lines [][]rune, text string, ver int) {
	if h.lexer == nil || h.ver == ver {
		return
	}
	h.ver = ver
	it, err := h.lexer.Tokenise(nil, text)
	if err != nil {
		h.colors = nil
		return
	}
	colors := make([][]lipgloss.Color, len(lines))
	row := 0
	for _, tok := range it.Tokens() {
		var c lipgloss.Color
		if e := syntaxStyle.Get(tok.Type); e.Colour.IsSet() {
			c = lipgloss.Color(e.Colour.String())
		}
		for _, r := range tok.Value {
			if r == '\n' {
				row++
			} else if row < len(colors) {
				colors[row] = append(colors[row], c)
			}
		}
	}
	h.colors = colors
}

func (h *highlighter) color(row, col int) lipgloss.Color {
	if row < len(h.colors) && col < len(h.colors[row]) {
		return h.colors[row][col]
	}
	return ""
}
