package syntax

import (
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
	"github.com/charmbracelet/lipgloss"
)

const colouredCodeChars = 64 << 10

func Highlight(code, language, syntaxTheme string) []string {
	code = strings.TrimSuffix(code, "\n")

	if len(code) > colouredCodeChars {
		return strings.Split(code, "\n")
	}

	lexer := lexers.Get(language)

	if lexer == nil {
		lexer = lexers.Fallback
	}

	tokens, err := chroma.Coalesce(lexer).Tokenise(nil, code)

	if err != nil {
		return strings.Split(code, "\n")
	}

	palette := styles.Get(syntaxTheme)
	lines := []string{""}

	for token := tokens(); token != chroma.EOF; token = tokens() {
		for i, part := range strings.Split(token.Value, "\n") {
			if i > 0 {
				lines = append(lines, "")
			}

			if part != "" {
				lines[len(lines)-1] += tokenStyle(palette, token.Type).Render(part)
			}
		}
	}

	return lines
}

func tokenStyle(palette *chroma.Style, kind chroma.TokenType) lipgloss.Style {
	entry := palette.Get(kind)
	st := lipgloss.NewStyle().Bold(entry.Bold == chroma.Yes).Italic(entry.Italic == chroma.Yes)

	if entry.Colour.IsSet() {
		st = st.Foreground(lipgloss.Color(entry.Colour.String()))
	}

	return st
}
