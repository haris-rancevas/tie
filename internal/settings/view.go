package settings

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"ide/internal/icons"
	"ide/internal/theme"
)

const pageWidth = 72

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
	width = min(width, pageWidth)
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
		if p.top+y == 0 {
			p.areas = append(p.areas, area{width - lipgloss.Width(closeLabel()), width, y, p.close})
		}
	}
	return strings.Join(out, "\n")
}

func (p *Panel) SectionsView(width, height int) string {
	out := make([]string, height)
	for y := range out {
		if y < len(p.schema.Categories) {
			style := lipgloss.NewStyle().Foreground(theme.Fg)
			if y == p.section() {
				style = p.rowStyle(p.selected, true)
			}
			category := p.schema.Categories[y]
			out[y] = style.Render(fit(category.Name, width))
		}
	}
	return strings.Join(out, "\n")
}

func closeLabel() string { return icons.Label(icons.UI().Close, "Close") + " " }

func (p *Panel) layout(width int, focused bool) []line {
	section := p.section()
	category := p.schema.Categories[section]
	title := " " + icons.Leading(category.Icon, lipgloss.NoColor{}) + muted(fit(category.Name, width-icons.LeadingWidth-lipgloss.Width(closeLabel())-1))
	lines := []line{{title + muted(closeLabel()), -1}, {"", -1}}
	for i, r := range p.rows() {
		if r.section != section {
			continue
		}
		switch r.kind {
		case rowGroup:
			if len(lines) > 2 {
				lines = append(lines, line{"", -1})
			}
			lines = append(lines, line{muted(" " + r.title), -1})
		case rowSetting:
			lines = append(lines, line{p.rowStyle(i, focused).Render(p.settingText(r, width)), i})
		case rowBinding:
			lines = append(lines, line{p.rowStyle(i, focused).Render(p.bindingText(r, width)), i})
		}
		for _, text := range strings.Split(ansi.Wordwrap(p.note(i, r), width-2, ""), "\n") {
			if text != "" {
				lines = append(lines, line{muted(" " + text), -1})
			}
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
	case p.recording:
		return "Press the new key, or esc to cancel"
	case p.message != "":
		return p.message
	case isClickBinding(r.binding):
		return "Modifier held while clicking"
	default:
		return "Press enter or click to set a new key"
	}
}

func (p *Panel) rowStyle(i int, focused bool) lipgloss.Style {
	switch {
	case i == p.selected && focused:
		return lipgloss.NewStyle().Foreground(theme.Accent).Bold(true)
	case i == p.selected:
		return lipgloss.NewStyle().Foreground(theme.Accent)
	default:
		return lipgloss.NewStyle().Foreground(theme.Fg)
	}
}

func (p *Panel) settingText(r row, width int) string {
	return labelAndValue(r.item.Label, p.valueLabel(r.item), width)
}

func (p *Panel) bindingText(r row, width int) string {
	return labelAndValue(actionLabel(r.binding.action), p.bindingValue(r.binding), width)
}

func labelAndValue(label, value string, width int) string {
	return " " + fit(label, width-lipgloss.Width(value)-3) + " " + value + " "
}

func (p *Panel) bindingValue(b binding) string {
	switch {
	case p.recording && b == p.rows()[p.selected].binding:
		return "…"
	case isClickBinding(b):
		return "‹ " + b.key + " ›"
	default:
		return keyLabel(b.key)
	}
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
	r := p.rows()[i]
	selectRow := func() bool { p.selected = i; return false }
	if r.kind == rowBinding && !isClickBinding(r.binding) {
		selectRow = func() bool { p.selected = i; return p.activate() }
	}
	p.areas = append(p.areas, area{0, width, y, selectRow})
	var value string
	switch {
	case r.kind == rowSetting:
		value = p.valueLabel(r.item)
	case isClickBinding(r.binding):
		value = p.bindingValue(r.binding)
	default:
		return
	}
	step := func(by int) func() bool { return func() bool { p.selected = i; return p.change(by) } }
	valueStart := width - 1 - lipgloss.Width(value)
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

func (p *Panel) ClickableAt(x, y int) bool {
	for _, a := range p.areas {
		if a.y == y && x >= a.x0 && x < a.x1 {
			return true
		}
	}
	return false
}

func (p *Panel) SectionCount() int { return len(p.schema.Categories) }

func (p *Panel) clickAt(x, y int) bool {
	for i := len(p.areas) - 1; i >= 0; i-- {
		if a := p.areas[i]; a.y == y && x >= a.x0 && x < a.x1 {
			return a.run()
		}
	}
	return false
}
