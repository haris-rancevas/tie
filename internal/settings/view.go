package settings

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"ide/internal/theme"
)

const keyColumnWidth = 14

type line struct {
	text string
	row  int
}

type area struct {
	x0, x1, y int
	run       func() bool
}

func fit(s string, width int) string {
	s = ansi.Truncate(s, width, "…")
	return s + strings.Repeat(" ", max(0, width-lipgloss.Width(s)))
}

func (p *Panel) View(width, height int, focused bool) string {
	p.lines = p.layout(width, focused)
	p.scrollToSelection(height)
	p.areas = nil
	out := make([]string, height)
	for y := range out {
		out[y] = strings.Repeat(" ", width)
		if i := p.top + y; i < len(p.lines) {
			out[y] = fit(p.lines[i].text, width)
			p.addAreas(p.lines[i].row, y, width)
		}
	}
	return strings.Join(out, "\n")
}

func (p *Panel) layout(width int, focused bool) []line {
	var lines []line
	for i, r := range p.rows() {
		switch r.kind {
		case rowGroup:
			if i > 0 {
				lines = append(lines, line{"", -1})
			}
			lines = append(lines, line{muted(r.title), -1})
		case rowSetting:
			lines = append(lines, line{p.rowStyle(i, focused).Render(p.settingText(r, width)), i})
		case rowBinding:
			lines = append(lines, line{p.rowStyle(i, focused).Render(p.bindingText(r, width)), i})
		}
		if note := p.note(i, r); note != "" {
			lines = append(lines, line{muted(" " + ansi.Truncate(note, width-2, "…")), -1})
		}
	}
	return lines
}

func muted(s string) string { return lipgloss.NewStyle().Foreground(theme.Muted).Render(s) }

func (p *Panel) note(i int, r row) string {
	switch {
	case i != p.selected:
		return ""
	case r.kind == rowSetting:
		return r.item.Description
	default:
		return p.message
	}
}

func (p *Panel) rowStyle(i int, focused bool) lipgloss.Style {
	switch {
	case i == p.selected && focused:
		return lipgloss.NewStyle().Background(theme.CursorRow).Foreground(theme.Fg)
	case i == p.selected:
		return lipgloss.NewStyle().Foreground(theme.Accent)
	default:
		return lipgloss.NewStyle().Foreground(theme.Fg)
	}
}

func (p *Panel) settingText(r row, width int) string {
	value := p.valueLabel(r.item)
	return " " + fit(r.item.Label, width-lipgloss.Width(value)-3) + " " + value + " "
}

func (p *Panel) bindingText(r row, width int) string {
	key := r.binding.key
	if p.recording && r.binding == p.rows()[p.selected].binding {
		key = "…"
	}
	return " " + fit(key, keyColumnWidth) + fit(r.binding.action, width-keyColumnWidth-1)
}

func (p *Panel) scrollToSelection(height int) {
	at := p.lineOf(p.selected)
	if at < p.top {
		p.top = at
	}
	if bottom := at + 1; bottom >= p.top+height {
		p.top = bottom - height + 1
	}
	p.top = max(0, min(p.top, len(p.lines)-height))
}

func (p *Panel) lineOf(row int) int {
	for i, l := range p.lines {
		if l.row == row {
			return i
		}
	}
	return 0
}

func (p *Panel) selectedLineIndex() int { return p.lineOf(p.selected) - p.top }

func (p *Panel) addAreas(i, y, width int) {
	if i < 0 {
		return
	}
	selectRow := func() bool { p.selected = i; return false }
	p.areas = append(p.areas, area{0, width, y, selectRow})
	r := p.rows()[i]
	if r.kind != rowSetting {
		return
	}
	step := func(by int) func() bool { return func() bool { p.selected = i; return p.change(by) } }
	valueStart := width - 1 - lipgloss.Width(p.valueLabel(r.item))
	p.areas = append(p.areas, area{valueStart, valueStart + 1, y, step(-1)}, area{width - 2, width - 1, y, step(1)})
}

func (p *Panel) mouse(msg tea.MouseMsg) bool {
	switch {
	case msg.Button == tea.MouseButtonWheelUp:
		p.top = max(0, p.top-3)
	case msg.Button == tea.MouseButtonWheelDown:
		p.top += 3
	case msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonLeft:
		return p.clickAt(msg.X, msg.Y)
	}
	return false
}

func (p *Panel) clickAt(x, y int) bool {
	for i := len(p.areas) - 1; i >= 0; i-- {
		if a := p.areas[i]; a.y == y && x >= a.x0 && x < a.x1 {
			return a.run()
		}
	}
	return false
}
