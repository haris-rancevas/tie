package settings

import (
	"strings"

	"tie/config"
)

const (
	lockedNote       = "init.lua"
	lockedSpacing    = 3
	lockedKeyMessage = " is set in init.lua"
)

func (p *Panel) isLocked(r row) bool {
	if r.kind == rowBinding {
		return p.bindingLocked(r.binding)
	}

	return p.locked.Settings[r.item.Key]
}

func (p *Panel) bindingLocked(b binding) bool {
	return p.locked.Bindings[config.Binding{Scope: b.context, Key: b.key}]
}

func (p *Panel) lockedValueLabel(item config.SettingItem) string {
	if on, isToggle := p.values[item.Key].(bool); isToggle {
		return withInitLuaLabel(onOff[on])
	}

	return withInitLuaLabel(p.choiceLabel(item))
}

func withInitLuaLabel(value string) string {
	return value + strings.Repeat(" ", lockedSpacing) + muted(lockedNote)
}
