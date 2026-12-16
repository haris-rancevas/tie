package panel

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func (p *Model) addAreas(l line, y, width int) {
	if l.row < 0 {
		return
	}

	p.areas = append(p.areas, area{0, width, y, p.rowAction(l.row)})

	if l.value {
		p.addValueAreas(l.row, y, width)
	}
}

func (p *Model) rowAction(i int) func() bool {
	if p.role(p.rows()[i]) == roleKeyBinding {
		return func() bool { p.selected = i; return p.activate() }
	}

	return func() bool { p.selected = i; return false }
}

func (p *Model) addValueAreas(i, y, width int) {
	r := p.rows()[i]
	end := width - sideMargin

	if r.kind == rowBinding {
		end = width
	}

	start := end - lipgloss.Width(p.rowValue(r))

	if p.role(r) == roleChoice {
		p.anchors[i] = anchor{start, y}
		p.areas = append(p.areas, area{start, end, y, func() bool { p.openDropdown(i); return false }})

		return
	}

	step := func(by int) func() bool { return func() bool { p.selected = i; return p.change(by) } }
	p.areas = append(p.areas, area{start, start + 1, y, step(-1)}, area{end - 1, end, y, step(1)})
}

func (p *Model) rowValue(r row) string {
	if r.kind == rowSetting {
		return p.valueLabel(r.item)
	}

	return p.bindingValue(r.binding)
}

func (p *Model) Dropdown() (view string, x, y int, open bool) {
	if _, shown := p.anchors[p.dropdownRow()]; !shown || p.dropdown == nil {
		return "", 0, 0, false
	}

	d := p.dropdown.menu

	return d.View(), d.X, d.Y, true
}

func (p *Model) dropdownRow() int {
	if p.dropdown == nil {
		return noSelection
	}

	return p.dropdown.row
}

func (p *Model) mouse(msg tea.MouseMsg) bool {
	if p.dropdown != nil {
		return p.dropdownInput(p.dropdown.menu.Mouse(msg))
	}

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

func (p *Model) SectionCount() int { return len(p.schema.Categories) }

func (p *Model) clickAt(x, y int) bool {
	for i := len(p.areas) - 1; i >= 0; i-- {
		if a := p.areas[i]; a.y == y && x >= a.x0 && x < a.x1 {
			return a.run()
		}
	}

	return false
}

func (p *Model) ClickableAt(x, y int) bool {
	if p.dropdown != nil {
		return p.dropdown.menu.HasItemAt(x, y)
	}

	for _, a := range p.areas {
		if a.y == y && x >= a.x0 && x < a.x1 {
			return true
		}
	}

	return false
}
