package markdown

import (
	"slices"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

func wrap(atoms []atom, width int) []line {
	width = max(1, width)
	atoms = tighten(atoms)
	var out []line
	var current []atom
	used, lastHadBadge := 0, false
	flush := func() {
		for len(current) > 0 && current[len(current)-1].space {
			current = current[:len(current)-1]
		}

		hasBadge := slices.ContainsFunc(current, func(a atom) bool { return a.badge })

		if hasBadge && lastHadBadge {
			out = append(out, line{})
		}

		out = append(out, drawLine(current))
		current, used, lastHadBadge = nil, 0, hasBadge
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
			a.capLeft, a.capRight = "", ""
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
				l.spots[last].plain = l.spots[last].plain || a.badge
			} else {
				l.spots = append(l.spots, spot{from: x, to: x + w, target: target, plain: a.badge})
			}
		}

		x += w
	}

	l.text = text.String()

	return l
}

// Rounded badge and chip ends stand in for the space beside them, which then only marks where a line may break.
// A chip end touching text is dropped, so code sits as close to its neighbours as a word would.
func tighten(atoms []atom) []atom {
	for i := range atoms {
		before, after := neighbour(atoms, i-1), neighbour(atoms, i+1)

		switch {
		case atoms[i].space && (before.badge && after.badge || before.capRight != "" || after.capLeft != ""):
			atoms[i].text = ""
		case atoms[i].capLeft != "" && touches(before):
			atoms[i].capLeft = ""
		}

		if atoms[i].capRight != "" && touches(after) {
			atoms[i].capRight = ""
		}
	}

	return atoms
}

func neighbour(atoms []atom, i int) atom {
	if i < 0 || i >= len(atoms) {
		return atom{brk: true}
	}

	return atoms[i]
}

func touches(a atom) bool { return !a.space && !a.brk }

func hardWrap(lines []line, width int) []line {
	var out []line

	for _, l := range lines {
		for _, part := range strings.Split(ansi.Hardwrap(l.text, width, true), "\n") {
			out = append(out, line{text: part})
		}
	}

	return out
}
