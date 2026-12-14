package highlighting

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const backgroundColoringChars = 64 << 10

type coloring struct {
	ver     int
	palette []lipgloss.Color
	shades  [][]uint8
}

type Highlighter struct {
	style   *chroma.Style
	lexer   chroma.Lexer
	colors  coloring
	working bool
}

type highlightedMsg struct {
	h      *Highlighter
	colors coloring
}

func IsTextFormat(path string, plainText []string) bool {
	name := filepath.Base(path)

	return lexers.Match(name) != nil || slices.Contains(plainText, name) || slices.Contains(plainText, filepath.Ext(name))
}

func New(path, styleName string) *Highlighter {
	h := &Highlighter{colors: coloring{ver: -1}, style: styles.Get(styleName)}

	if l := lexers.Match(path); l != nil {
		h.lexer = chroma.Coalesce(l)
	}

	return h
}

func (h *Highlighter) stale(ver int) bool { return h.lexer != nil && h.colors.ver != ver }

func (h *Highlighter) Update(text func() string, lines [][]rune, ver int) {
	if h.stale(ver) && characters(lines) <= backgroundColoringChars {
		h.colors = h.colorize(text(), len(lines), ver)
	}
}

func (h *Highlighter) Background(text func() string, lines [][]rune, ver int) tea.Cmd {
	if !h.stale(ver) || h.working || characters(lines) <= backgroundColoringChars {
		return nil
	}

	h.working = true
	source, lineCount := text(), len(lines)

	return func() tea.Msg { return highlightedMsg{h, h.colorize(source, lineCount, ver)} }
}

func characters(lines [][]rune) int {
	count := 0

	for _, line := range lines {
		count += len(line) + 1
	}

	return count
}

func Highlighted(msg tea.Msg) bool {
	done, ok := msg.(highlightedMsg)

	if ok {
		done.h.colors, done.h.working = done.colors, false
	}

	return ok
}

func (h *Highlighter) tokens(text string) []chroma.Token {
	it, err := h.lexer.Tokenise(nil, text)

	if err != nil {
		return nil
	}

	return refineNames(it.Tokens())
}

func refineNames(tokens []chroma.Token) []chroma.Token {
	for i, tok := range tokens {
		if tok.Type != chroma.Name && tok.Type != chroma.NameOther {
			continue
		}

		switch {
		case strings.HasPrefix(neighbour(tokens, i, 1), "("):
			tokens[i].Type = chroma.NameFunction
		case strings.HasSuffix(neighbour(tokens, i, -1), "."):
			tokens[i].Type = chroma.NameProperty
		default:
			tokens[i].Type = chroma.Name
		}
	}

	return tokens
}

func neighbour(tokens []chroma.Token, i, step int) string {
	for j := i + step; j >= 0 && j < len(tokens); j += step {
		if text := strings.TrimSpace(tokens[j].Value); text != "" {
			return text
		}
	}

	return ""
}
