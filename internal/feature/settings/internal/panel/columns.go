package panel

import (
	"strings"

	"github.com/charmbracelet/lipgloss"

	"tie/internal/feature/settings/internal/panel/bindings"
	"tie/internal/ui"
	"tie/internal/ui/theme"
)

func (p *Model) valueColumn(section int) int {
	widest := 0

	for _, r := range p.rows() {
		if r.section == section && r.kind == rowSetting {
			widest = max(widest, p.widestValue(r.item))
		}
	}

	return widest
}

const minTextColumn = 32

func (p *Model) settingBlock(i int, r row, width, valueWidth int, focused bool) []line {
	style := p.rowStyle(i, focused)
	textWidth := width - 2*sideMargin - columnGap - valueWidth

	if textWidth < minTextColumn {
		return p.stackedBlock(i, r, width, style)
	}

	texts := []string{style.Render(r.item.Label)}

	for _, text := range wrap(r.item.Description, textWidth) {
		texts = append(texts, muted(text))
	}

	center := (len(texts) - 1) / 2
	block := make([]line, len(texts))

	for k, text := range texts {
		value := strings.Repeat(" ", valueWidth)

		if k == center {
			label := p.valueLabel(r.item)
			value = strings.Repeat(" ", valueWidth-lipgloss.Width(label)) + style.Render(label)
		}

		block[k] = line{margin + fit(text, textWidth) + strings.Repeat(" ", columnGap) + value + margin, i, k == center}
	}

	return block
}

func (p *Model) stackedBlock(i int, r row, width int, style lipgloss.Style) []line {
	value := p.valueLabel(r.item)
	labelWidth := max(0, width-2*sideMargin-columnGap-lipgloss.Width(value))
	block := []line{{margin + style.Render(fit(r.item.Label, labelWidth)) + strings.Repeat(" ", columnGap) + style.Render(value) + margin, i, true}}

	for _, text := range wrap(r.item.Description, width-2*sideMargin) {
		block = append(block, line{margin + muted(text), i, false})
	}

	return block
}

func (p *Model) bindingText(i int, r row, width int, focused bool) string {
	style := p.rowStyle(i, focused)
	keyStyle := lipgloss.NewStyle().Foreground(theme.Muted)

	if i == p.selected {
		keyStyle = style
	}

	value := p.bindingValue(r.binding)
	label := fit(ui.ActionLabel(r.binding.Action), width-lipgloss.Width(value)-sideMargin-1)

	return strings.Repeat(" ", sideMargin) + style.Render(label) + " " + keyStyle.Render(value)
}

func (p *Model) bindingValue(b bindings.Binding) string {
	switch {
	case p.recording && b == p.rows()[p.selected].binding:
		return "…"
	case b.IsClick():
		return "‹ " + b.Key + " ›"
	default:
		return ui.KeyLabel(b.Key)
	}
}
