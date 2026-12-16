package panel

import (
	tea "github.com/charmbracelet/bubbletea"
)

func (p *Model) section() int { return p.current }

func (p *Model) SelectSection(section int) {
	if section < 0 || section >= len(p.schema.Categories) {
		return
	}

	p.current, p.selected, p.top, p.recording = section, noSelection, 0, false
}

func (p *Model) hasSelection() bool { return p.selected != noSelection }

func (p *Model) move(step int) {
	p.message = ""

	if p.leavesSection(step) && p.hiddenBeyond(step) {
		p.top += step
		p.followSelection = false

		return
	}

	if p.hasSelection() {
		p.selected = p.nextSelectable(p.selected, step)
	} else {
		p.selected = p.edgeOf(p.current, step)
	}

	p.enterSection(p.rows()[p.selected].section)
}

func (p *Model) enterSection(section int) {
	if section != p.current {
		p.top = 0
	}

	p.current = section
}

func (p *Model) leavesSection(step int) bool {
	if !p.hasSelection() {
		return false
	}

	next := p.nextSelectable(p.selected, step)

	return next == p.selected || p.rows()[next].section != p.current
}

func (p *Model) edgeOf(section, step int) int {
	rows := p.rows()
	first, last := 0, len(rows)-1

	if step < 0 {
		first, last = last, first
	}

	for i := first; i != last+step; i += step {
		if rows[i].section == section && rows[i].kind != rowGroup {
			return i
		}
	}

	return p.nextSelectable(-1, 1)
}

var contextTitles = map[string]string{"global": "Global keys", "editor": "Editor keys", "tree": "Explorer keys"}

func (p *Model) nextSelectable(from, step int) int {
	rows := p.rows()

	for i := from + step; i >= 0 && i < len(rows); i += step {
		if rows[i].kind != rowGroup {
			return i
		}
	}

	return max(0, from)
}

func (p *Model) Update(msg tea.Msg) (changed bool) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return p.key(msg)
	case tea.MouseMsg:
		return p.mouse(msg)
	}

	return false
}

func (p *Model) key(msg tea.KeyMsg) bool {
	p.followSelection = true

	switch {
	case p.recording:
		return p.record(msg.String())
	case p.dropdown != nil:
		return p.dropdownInput(p.dropdown.menu.Key(msg))
	}

	return p.navigate(msg.String())
}

var navigation = map[string]func(p *Model){
	"esc":  (*Model).close,
	"up":   func(p *Model) { p.move(-1) },
	"down": func(p *Model) { p.move(1) },
}

var edits = map[string]func(p *Model) bool{
	"left":  func(p *Model) bool { return p.change(-1) },
	"right": func(p *Model) bool { return p.change(1) },
	" ":     (*Model).activate,
	"enter": (*Model).activate,
}

func (p *Model) navigate(key string) bool {
	if move, ok := navigation[key]; ok {
		move(p)

		return false
	}

	edit, ok := edits[key]

	return ok && p.hasSelection() && edit(p)
}
