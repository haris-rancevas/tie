package menu

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"ide/config"
	"ide/internal/icons"
	"ide/internal/theme"
)

type Model struct {
	items     []config.MenuItem
	shortcuts map[string]string
	cursor    int
	X, Y      int
}

func New(items []config.MenuItem, shortcuts map[string]string, x, y int) *Model {
	m := &Model{items: items, shortcuts: shortcuts, X: x, Y: y, cursor: -1}
	m.move(1)
	return m
}

func (m *Model) innerWidth() int {
	width := 0
	for _, item := range m.items {
		width = max(width, lipgloss.Width(item.Label)+icons.LeadingWidth+m.shortcutWidth(item))
	}
	return width + 2
}

func (m *Model) Width() int  { return m.innerWidth() + 2 }
func (m *Model) Height() int { return len(m.items) + 2 }

func (m *Model) ItemPosition(i int) (x, y int) { return m.X + 1, m.Y + 1 + i }

func (m *Model) itemAt(x, y int) (int, bool) {
	i := y - m.Y - 1
	inside := x > m.X && x < m.X+m.Width()-1 && i >= 0 && i < len(m.items)
	return i, inside
}

func (m *Model) move(step int) {
	for i := m.cursor + step; i >= 0 && i < len(m.items); i += step {
		if !m.items[i].IsSeparator() {
			m.cursor = i
			return
		}
	}
}

func (m *Model) chosen() (string, bool) { return m.items[m.cursor].Action, true }

func (m *Model) Key(msg tea.KeyMsg) (action string, done bool) {
	switch msg.Type {
	case tea.KeyUp:
		m.move(-1)
	case tea.KeyDown:
		m.move(1)
	case tea.KeyEnter:
		return m.chosen()
	case tea.KeyEsc:
		return "", true
	}
	return "", false
}

func (m *Model) Mouse(msg tea.MouseMsg) (action string, done bool) {
	i, inside := m.itemAt(msg.X, msg.Y)
	isPress := msg.Action == tea.MouseActionPress
	switch {
	case !inside:
		return "", isPress
	case m.items[i].IsSeparator():
		return "", false
	case isPress:
		m.cursor = i
		return m.chosen()
	default:
		m.cursor = i
		return "", false
	}
}

func (m *Model) View() string {
	rows := make([]string, len(m.items))
	for i, item := range m.items {
		rows[i] = m.row(i, item)
	}
	return lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(theme.Border).
		Background(theme.PanelBg).Render(strings.Join(rows, "\n"))
}

func (m *Model) row(i int, item config.MenuItem) string {
	width := m.innerWidth()
	if item.IsSeparator() {
		return theme.Gutter.Background(theme.PanelBg).Render(strings.Repeat("─", width))
	}
	style := lipgloss.NewStyle().Background(theme.PanelBg).Foreground(theme.Fg).Width(width)
	if i == m.cursor {
		style = style.Background(theme.SelBg)
	}
	shortcut := lipgloss.NewStyle().Foreground(theme.Muted).Background(style.GetBackground()).Render(m.shortcuts[item.Action])
	gap := strings.Repeat(" ", max(1, width-2-icons.LeadingWidth-lipgloss.Width(item.Label)-lipgloss.Width(shortcut)))
	return style.Render(" " + icons.Leading(icons.ForAction(item.Action), style.GetBackground()) + item.Label + gap + shortcut)
}

func (m *Model) shortcutWidth(item config.MenuItem) int {
	if key := m.shortcuts[item.Action]; key != "" {
		return lipgloss.Width(key) + 3
	}
	return 0
}
