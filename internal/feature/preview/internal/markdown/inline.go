package markdown

import (
	"regexp"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"tie/internal/ui/theme"
)

const (
	overflow = "…"
	taskDone = "[✓] "
	taskOpen = "[ ] "
)

var (
	htmlTag  = regexp.MustCompile(`(?is)^<(/?)([a-z][a-z0-9]*)\b([^>]*?)/?>$`)
	htmlAttr = regexp.MustCompile(`(?is)\b([a-z-]+)\s*=\s*"([^"]*)"`)
)

type style struct {
	bold, italic, strike, code bool
	color                      lipgloss.TerminalColor
	link                       string
}

func (s style) render(text string) string {
	st := lipgloss.NewStyle().Bold(s.bold).Italic(s.italic).Strikethrough(s.strike)

	if s.color != nil {
		st = st.Foreground(s.color)
	}

	if s.code {
		st = st.Foreground(theme.Fg).Background(theme.Border)
	}

	if s.link != "" {
		st = st.Foreground(theme.Accent).Underline(true)
	}

	return st.Render(text)
}

type atom struct {
	text, styled string
	style        style
	space, brk   bool
}

func (a atom) width() int {
	if a.styled != "" {
		return lipgloss.Width(a.styled)
	}

	return lipgloss.Width(a.text)
}

func (a atom) draw() string {
	if a.styled != "" {
		return a.styled
	}

	return a.style.render(a.text)
}

func words(text string, s style) []atom {
	var out []atom

	for i, word := range strings.Split(text, " ") {
		if i > 0 {
			out = append(out, atom{text: " ", style: s, space: true})
		}

		if word != "" {
			out = append(out, atom{text: word, style: s})
		}
	}

	return out
}
