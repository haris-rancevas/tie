package panel

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"tie/internal/ui/theme"
)

const (
	PageWidth    = 72
	columnGap    = 3
	sideMargin   = 1
	versionLabel = "Version "
)

type line struct {
	text  string
	row   int
	value bool
}

type anchor struct{ x, y int }

type area struct {
	x0, x1, y int
	run       func() bool
}

func fit(s string, width int) string {
	s = ansi.Truncate(s, width, "…")

	return s + strings.Repeat(" ", max(0, width-lipgloss.Width(s)))
}

func (p *Model) View(width, height int, focused bool) string {
	width = min(width, PageWidth)
	height = max(0, height)
	p.followSelection = p.followSelection || height != p.height
	p.lines = p.layout(width, focused)
	p.height = height
	p.scrollToSelection()
	p.areas, p.anchors = nil, map[int]anchor{}
	out := make([]string, height)

	for y := range out {
		out[y] = strings.Repeat(" ", width)

		if i := p.top + y; i < len(p.lines) {
			out[y] = fit(p.lines[i].text, width)
			p.addAreas(p.lines[i], y, width)
		}
	}

	if a, shown := p.anchors[p.dropdownRow()]; shown && p.dropdown != nil {
		p.placeDropdown(max(0, min(a.x, width-p.dropdown.menu.Width())), a.y+1, height)
	}

	return strings.Join(out, "\n")
}

func (p *Model) SectionsView(width, height int) string {
	height = max(0, height)
	out := make([]string, height)

	for y := range out {
		if y < len(p.schema.Categories) {
			style := lipgloss.NewStyle().Foreground(theme.Fg)

			if y == p.section() {
				style = style.Foreground(theme.Accent).Bold(true)
			}

			category := p.schema.Categories[y]
			out[y] = style.Render(fit(category.Name, width))
		}
	}

	if p.version != "" && height > len(p.schema.Categories) {
		out[height-1] = muted(fit(p.version, width))
	}

	return strings.Join(out, "\n")
}
