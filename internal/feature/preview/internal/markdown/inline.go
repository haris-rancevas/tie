package markdown

import (
	"regexp"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"tie/internal/ui/icons"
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
	chipFrom                   int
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
		st = st.Foreground(theme.Accent)
	}

	return st.Render(text)
}

type atom struct {
	text, styled      string
	style             style
	space, brk, badge bool
	capLeft, capRight string
}

func (a atom) width() int { return lipgloss.Width(a.draw()) }

func (a atom) draw() string {
	if a.styled != "" {
		return a.capLeft + a.styled + a.capRight
	}

	return a.capLeft + a.style.render(a.text) + a.capRight
}

func (d *document) linkIcon(s style) []atom {
	if d.opts.LinkIcon == nil {
		return nil
	}

	icon := d.opts.LinkIcon(s.link)

	if icon == "" {
		return nil
	}

	return []atom{{text: icon, styled: icon, style: s}, {text: " ", style: s}}
}

func chip(atoms []atom) []atom {
	first, last := -1, -1

	for i, a := range atoms {
		if !a.space {
			if first < 0 {
				first = i
			}

			last = i
		}
	}

	if first < 0 {
		return atoms
	}

	atoms[first].capLeft = icons.Rounded("left", theme.Border)
	atoms[last].capRight = icons.Rounded("right", theme.Border)

	return atoms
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
