package settings

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"ide/config"
	"ide/internal/theme"
)

const categoryWidth = 18

type area struct {
	x0, x1, y int
	run       func()
}

func (d *Dialog) addArea(col, row, width int, run func()) {
	d.areas = append(d.areas, area{d.x + 1 + col, d.x + 1 + col + width, d.y + 1 + row, run})
}

func (d *Dialog) mouse(msg tea.MouseMsg) {
	switch {
	case msg.Button == tea.MouseButtonWheelUp:
		d.move(-1)
	case msg.Button == tea.MouseButtonWheelDown:
		d.move(1)
	case msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonLeft:
		d.clickAt(msg.X, msg.Y)
	}
}

func (d *Dialog) clickAt(x, y int) {
	for i := len(d.areas) - 1; i >= 0; i-- {
		if a := d.areas[i]; a.y == y && x >= a.x0 && x < a.x1 {
			a.run()
			return
		}
	}
}

func (d *Dialog) innerWidth() int   { return max(20, d.w-2) }
func (d *Dialog) bodyHeight() int   { return max(3, d.h-4) }
func (d *Dialog) contentWidth() int { return d.innerWidth() - categoryWidth - 3 }

func fit(s string, width int) string {
	s = ansi.Truncate(s, width, "…")
	return s + strings.Repeat(" ", max(0, width-lipgloss.Width(s)))
}

func (d *Dialog) View() string {
	d.areas = nil
	left, right := d.categoryRows(), d.contentRows()
	lines := make([]string, 0, d.h-2)
	for row := 0; row < d.bodyHeight(); row++ {
		lines = append(lines, fit(left[row], categoryWidth)+theme.Gutter.Render(" │ ")+fit(right[row], d.contentWidth()))
	}
	lines = append(lines, "", d.footer())
	frame := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderTop(false).BorderForeground(theme.Accent)
	return d.titleBorder() + "\n" + frame.Render(strings.Join(lines, "\n"))
}

func (d *Dialog) titleBorder() string {
	border := lipgloss.NewStyle().Foreground(theme.Accent)
	title := lipgloss.NewStyle().Foreground(theme.Accent).Bold(true).Render(" Settings ")
	rest := max(0, d.innerWidth()-1-lipgloss.Width(title))
	return border.Render("╭─") + title + border.Render(strings.Repeat("─", rest)+"╮")
}

func (d *Dialog) categoryRows() []string {
	rows := make([]string, d.bodyHeight())
	for i, category := range d.schema.Categories[:min(len(d.schema.Categories), len(rows))] {
		rows[i] = d.categoryStyle(i).Render(fit(" "+category.Name, categoryWidth))
		d.addArea(0, i, categoryWidth, func() { d.selectCategory(i); d.pane = paneCategories })
	}
	return rows
}

func (d *Dialog) categoryStyle(i int) lipgloss.Style {
	switch {
	case i == d.category && d.pane == paneCategories:
		return theme.TreeSel
	case i == d.category:
		return lipgloss.NewStyle().Foreground(theme.Accent).Bold(true)
	default:
		return lipgloss.NewStyle().Foreground(theme.Fg)
	}
}

func (d *Dialog) contentRows() []string {
	rows := make([]string, d.bodyHeight())
	top := 0
	if d.searching {
		rows[0] = theme.Prompt.Render(" Search: " + d.query + "█ ")
		top = 2
	}
	if d.currentCategory().Keybindings {
		d.bindingRows(rows, top)
	} else {
		d.settingRows(rows, top)
	}
	return rows
}

func scrollStart(selected, perPage int) int { return max(0, selected-perPage+1) }

func (d *Dialog) settingRows(rows []string, top int) {
	items := d.currentCategory().Items
	perPage := max(1, (len(rows)-top)/3)
	for i := scrollStart(d.item, perPage); i < len(items) && top+2 < len(rows); i++ {
		d.settingRow(rows, top, i, items[i])
		top += 3
	}
}

func (d *Dialog) settingRow(rows []string, row, i int, item config.SettingItem) {
	width, x := d.contentWidth(), categoryWidth+3
	value := d.valueLabel(item)
	label := lipgloss.NewStyle().Bold(true).Foreground(theme.Fg).Render(item.Label)
	rows[row] = d.itemStyle(i).Render(fit(" "+label, width-lipgloss.Width(value)-1) + value + " ")
	rows[row+1] = theme.Gutter.Render(" " + item.Description)
	valueX := x + width - lipgloss.Width(value) - 1
	choose := func(step int) func() { return func() { d.item, d.pane = i, paneItems; d.change(item, step) } }
	d.addArea(x, row, width, func() { d.item, d.pane = i, paneItems })
	if _, isToggle := d.values[item.Key].(bool); isToggle {
		d.addArea(valueX, row, lipgloss.Width(value), choose(1))
		return
	}
	d.addArea(valueX, row, 1, choose(-1))
	d.addArea(x+width-2, row, 1, choose(1))
}

func (d *Dialog) itemStyle(i int) lipgloss.Style {
	if i == d.item && d.pane == paneItems {
		return lipgloss.NewStyle().Background(theme.CursorRow)
	}
	return lipgloss.NewStyle()
}

func (d *Dialog) bindingRows(rows []string, top int) {
	rows[top] = theme.Gutter.Render(bindingLine("Key", "Action", "Context"))
	bindings := d.bindings()
	visible := len(rows) - top - 1
	for i := scrollStart(d.item, visible); i < len(bindings) && top+1 < len(rows); i++ {
		top++
		b := bindings[i]
		rows[top] = d.itemStyle(i).Render(fit(bindingLine(b.key, b.action, b.context), d.contentWidth()))
		d.addArea(categoryWidth+3, top, d.contentWidth(), func() { d.item, d.pane = i, paneItems })
	}
}

func bindingLine(key, action, context string) string {
	return fmt.Sprintf(" %-16s %-24s %s", key, action, context)
}

type button struct {
	label string
	run   func()
}

func (d *Dialog) footer() string {
	buttons := []button{{"[ Save ]", d.save}, {"[ Cancel ]", d.requestClose}}
	message := theme.Gutter.Render(d.message)
	if d.confirming {
		buttons = []button{{"[ Save ]", d.save}, {"[ Discard ]", d.discard}, {"[ Cancel ]", func() { d.confirming = false }}}
		message = lipgloss.NewStyle().Foreground(theme.WarnFg).Render("Unsaved changes")
	}
	left := " " + theme.Gutter.Render("[ User ]") + "  " + message
	return left + d.buttonRow(buttons, lipgloss.Width(left))
}

func (d *Dialog) buttonRow(buttons []button, used int) string {
	labels := make([]string, len(buttons))
	for i, b := range buttons {
		labels[i] = b.label
	}
	row := strings.Join(labels, " ")
	x := max(used+1, d.innerWidth()-lipgloss.Width(row)-1)
	footerRow := d.bodyHeight() + 1
	for _, b := range buttons {
		d.addArea(x, footerRow, lipgloss.Width(b.label), b.run)
		x += lipgloss.Width(b.label) + 1
	}
	return strings.Repeat(" ", max(1, d.innerWidth()-used-lipgloss.Width(row)-1)) + lipgloss.NewStyle().Foreground(theme.Fg).Render(row) + " "
}
