package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

func Overlay(base, box string, x, y int) string {
	lines := strings.Split(base, "\n")
	for i, bl := range strings.Split(box, "\n") {
		row := y + i
		if row < 0 || row >= len(lines) {
			continue
		}
		line := lines[row]
		left := ansi.Truncate(line, x, "")
		if pad := x - ansi.StringWidth(left); pad > 0 {
			left += strings.Repeat(" ", pad)
		}
		right := ansi.TruncateLeft(line, x+ansi.StringWidth(bl), "")
		lines[row] = left + bl + right
	}
	return strings.Join(lines, "\n")
}

func PlaceNear(screen, popup string, anchorX, anchorY, width, top, bottom int) string {
	above, below := anchorY-top, bottom-anchorY
	opensUp := lipgloss.Height(popup) > below && above > below
	room := below
	if opensUp {
		room = above
	}
	box := clipBox(popup, room)
	y := anchorY + 1
	if opensUp {
		y = anchorY - lipgloss.Height(box)
	}
	x := max(0, min(anchorX, width-lipgloss.Width(box)))
	return Overlay(screen, box, x, y)
}

func clipBox(box string, height int) string {
	lines := strings.Split(box, "\n")
	if len(lines) <= height || height < 2 {
		return box
	}
	return strings.Join(append(lines[:height-1], lines[len(lines)-1]), "\n")
}
