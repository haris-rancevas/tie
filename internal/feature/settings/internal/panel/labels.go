package panel

import (
	"strings"

	"github.com/charmbracelet/lipgloss"

	"tie/config"
	"tie/internal/ui/icons"
)

func (p *Model) valueLabel(item config.SettingItem) string {
	if on, isToggle := p.values[item.Key].(bool); isToggle {
		return toggleLabel(on)
	}

	return dropdownLabel(p.choiceLabel(item))
}

func toggleLabel(on bool) string { return "‹ " + onOff[on] + " ›" }

func dropdownLabel(choice string) string { return choice + " " + icons.UI().Dropdown }

func (p *Model) widestValue(item config.SettingItem) int {
	if p.isToggle(item) {
		return max(lipgloss.Width(toggleLabel(true)), lipgloss.Width(toggleLabel(false)))
	}

	widest := lipgloss.Width(p.valueLabel(item))

	for i := range p.choices(item) {
		widest = max(widest, lipgloss.Width(dropdownLabel(p.labelOf(item, i))))
	}

	return widest
}

func (p *Model) choiceLabel(item config.SettingItem) string {
	if i := p.choiceIndex(item); i != noChoice {
		return p.labelOf(item, i)
	}

	return strings.TrimSpace(formatValue(p.values[item.Key]) + " " + item.Unit)
}

func (p *Model) labelOf(item config.SettingItem, i int) string {
	if i < len(item.Labels) {
		return item.Labels[i]
	}

	choices := p.choices(item)

	if i >= len(choices) {
		return ""
	}

	return strings.TrimSpace(formatValue(choices[i]) + " " + item.Unit)
}
