package markdown

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

func wrap(atoms []atom, width int) []line {
	width = max(1, width)
	var out []line
	var current []atom
	used := 0
	flush := func() {
		for len(current) > 0 && current[len(current)-1].space {
			current = current[:len(current)-1]
		}

		out = append(out, drawLine(current))
		current, used = nil, 0
	}

	for _, a := range atoms {
		switch {
		case a.brk:
			flush()
			continue
		case a.space && used == 0:
			continue
		case used > 0 && used+a.width() > width:
			flush()

			if a.space {
				continue
			}
		}

		if a.styled != "" && a.width() > width {
			a.styled = ansi.Truncate(a.styled, width, overflow)
		}

		for a.styled == "" && a.width() > width {
			head := ansi.Truncate(a.text, width-used, "")

			if head == "" {
				head = string([]rune(a.text)[:1])
			}

			current = append(current, atom{text: head, style: a.style})
			flush()
			a.text = strings.TrimPrefix(a.text, head)
		}

		current = append(current, a)
		used += a.width()
	}

	if len(current) > 0 {
		flush()
	}

	return out
}

func drawLine(atoms []atom) line {
	var l line
	var text strings.Builder
	x := 0

	for _, a := range atoms {
		w := a.width()
		text.WriteString(a.draw())

		if target := a.style.link; target != "" {
			if last := len(l.spots) - 1; last >= 0 && l.spots[last].target == target && l.spots[last].to == x {
				l.spots[last].to += w
			} else {
				l.spots = append(l.spots, spot{from: x, to: x + w, target: target})
			}
		}

		x += w
	}

	l.text = text.String()

	return l
}

func hardWrap(lines []line, width int) []line {
	var out []line

	for _, l := range lines {
		for _, part := range strings.Split(ansi.Hardwrap(l.text, width, true), "\n") {
			out = append(out, line{text: part})
		}
	}

	return out
}
