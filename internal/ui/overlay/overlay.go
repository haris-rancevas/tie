package overlay

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

func FitX(box string, x, width int) int { return max(0, min(x, width-lipgloss.Width(box))) }

func Draw(base, box string, x, y int) string {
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

type placement struct {
	x, y, room int
	up         bool
}

func near(popup string, anchorX, anchorY, width, top, bottom int) placement {
	above, below := anchorY-top, bottom-anchorY
	p := placement{room: below, up: lipgloss.Height(popup) > below && above > below}

	if p.up {
		p.room = above
	}

	height := lipgloss.Height(clipBox(popup, p.room))
	p.y = anchorY + 1

	if p.up {
		p.y = anchorY - height
	}

	p.x = FitX(popup, anchorX, width)

	return p
}

func PlaceNear(screen, popup string, anchorX, anchorY, width, top, bottom int) string {
	p := near(popup, anchorX, anchorY, width, top, bottom)

	return Draw(screen, clipBox(popup, p.room), p.x, p.y)
}

func SideRoom(popup string, anchorX, width int) int {
	x := FitX(popup, anchorX, width)

	return max(x, width-x-lipgloss.Width(popup))
}

func PlaceWithSide(screen, popup, side string, anchorX, anchorY, width, top, bottom int) string {
	p := near(popup, anchorX, anchorY, width, top, bottom)
	box, panel := clipBox(popup, p.room), clipBox(side, p.room)
	x := p.x + lipgloss.Width(box)

	if x+lipgloss.Width(panel) > width {
		x = max(0, p.x-lipgloss.Width(panel))
	}

	y := p.y

	if p.up {
		y = p.y + lipgloss.Height(box) - lipgloss.Height(panel)
	}

	return Draw(Draw(screen, box, p.x, p.y), panel, x, y)
}

func clipBox(box string, height int) string {
	lines := strings.Split(box, "\n")

	if len(lines) <= height || height < 2 {
		return box
	}

	return strings.Join(append(lines[:height-1], lines[len(lines)-1]), "\n")
}
