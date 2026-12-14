package panel

import (
	"fmt"

	"tie/config"
)

type role int

const (
	roleGroup role = iota
	roleKeyBinding
	roleClickBinding
	roleToggle
	roleChoice
)

func (p *Model) role(r row) role {
	switch {
	case r.kind == rowGroup:
		return roleGroup
	case r.kind == rowBinding && r.binding.IsClick():
		return roleClickBinding
	case r.kind == rowBinding:
		return roleKeyBinding
	case p.isToggle(r.item):
		return roleToggle
	default:
		return roleChoice
	}
}

func (p *Model) activate() bool {
	switch r := p.rows()[p.selected]; p.role(r) {
	case roleClickBinding:
		p.rebind(r.binding, r.binding.NextClick(1))
		return true
	case roleKeyBinding:
		p.recording = true
	case roleChoice:
		p.openDropdown(p.selected)
	case roleToggle:
		return p.change(1)
	}

	return false
}

func (p *Model) change(step int) bool {
	switch r := p.rows()[p.selected]; p.role(r) {
	case roleClickBinding:
		p.rebind(r.binding, r.binding.NextClick(step))
		return true
	case roleToggle:
		p.values[r.item.Key] = !p.values[r.item.Key].(bool)

		return true
	case roleChoice:
		return p.stepChoice(r.item, step)
	}

	return false
}

func (p *Model) stepChoice(item config.SettingItem, step int) bool {
	choices := p.choices(item)

	if len(choices) == 0 {
		return false
	}

	p.values[item.Key] = choices[(max(0, p.choiceIndex(item))+step+len(choices))%len(choices)]

	return true
}

func (p *Model) choices(item config.SettingItem) []any {
	if set, named := p.choiceSets[item.ChoicesFrom]; named {
		return set
	}

	return item.Choices
}

func (p *Model) choiceIndex(item config.SettingItem) int {
	current := fmt.Sprint(p.values[item.Key])

	for i, choice := range p.choices(item) {
		if fmt.Sprint(choice) == current {
			return i
		}
	}

	return noChoice
}

const noChoice = -1

func (p *Model) isToggle(item config.SettingItem) bool {
	_, toggle := p.values[item.Key].(bool)

	return toggle
}
