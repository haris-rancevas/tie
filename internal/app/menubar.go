package app

import (
	"maps"
	"slices"
	"strings"
	"tie/internal/ui"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"tie/internal/icons"
	"tie/internal/theme"
)

const (
	menuBarHeight    = 1
	barPadding       = 1
	menuTitlePadding = 2
)

func (m *Model) menuBarView() string {
	var bar strings.Builder
	m.menuTitleAreas = make([]ui.Span, len(m.cfg.Menus.MenuBar))
	x := barPadding
	bar.WriteString(strings.Repeat(" ", barPadding))
	for i, menu := range m.cfg.Menus.MenuBar {
		pad := strings.Repeat(" ", menuTitlePadding)
		label := m.menuTitleStyle(i).Render(pad + menu.Title + pad)
		m.menuTitleAreas[i] = ui.Span{Start: x, End: x + lipgloss.Width(label)}
		bar.WriteString(label)
		x += lipgloss.Width(label)
	}
	bar.WriteString(strings.Repeat(" ", m.paletteButtonX()-x))
	bar.WriteString(m.paletteButton())
	x = m.paletteButtonX() + paletteButtonWidth
	return bar.String() + strings.Repeat(" ", max(0, m.tabsX()-x)) + m.tabBar()
}

const (
	paletteButtonGap   = 4
	paletteButtonWidth = 1
)

func (m *Model) paletteButtonX() int { return m.refreshButtonX() }

func (m *Model) onPaletteButton(x, y int) bool {
	return y < menuBarHeight && x == m.paletteButtonX()
}

func (m *Model) paletteButton() string {
	color := theme.Muted
	if m.paletteButtonHover {
		color = theme.Accent
	}
	return lipgloss.NewStyle().Foreground(color).Render(icons.UI().Palette)
}

func (m *Model) minSidebarWidth() int {
	return m.menusWidth() + paletteButtonGap + paletteButtonWidth + refreshButtonMargin
}

func (m *Model) menusWidth() int {
	width := barPadding
	for _, menu := range m.cfg.Menus.MenuBar {
		width += lipgloss.Width(menu.Title) + 2*menuTitlePadding
	}
	return width
}

func (m *Model) tabsX() int {
	return m.editorX()
}

func (m *Model) menuTitleStyle(i int) lipgloss.Style {
	switch i {
	case m.openMenuTitle:
		return theme.TreeSel
	case m.menuHover:
		return theme.Tab.Foreground(theme.Fg)
	}
	return theme.Tab
}

func (m *Model) menuTitleAt(x int) (int, bool) {
	for i, area := range m.menuTitleAreas {
		if area.Contains(x) {
			return i, true
		}
	}
	return -1, false
}

func (m *Model) menuBarMouse(msg tea.MouseMsg) tea.Cmd {
	if m.onPaletteButton(msg.X, msg.Y) {
		return m.paletteButtonMouse(msg)
	}
	i, onTitle := m.menuTitleAt(msg.X)
	m.menuHover = i
	if onTitle && ui.IsLeftClick(msg) {
		m.openMenuBar(i)
	}
	return nil
}

func (m *Model) openMenuBar(i int) {
	m.openMenu(m.cfg.Menus.MenuBar[i].Items, m.shortcuts(m.cfg.Keymap.Global, m.cfg.Keymap.Editor), m.tree.CurrentPath(), m.menuTitleAreas[i].Start, menuBarHeight)
	m.openMenuTitle = i
}

func (m *Model) isMenuBarClick(msg tea.MouseMsg) bool {
	return msg.Y < menuBarHeight && ui.IsLeftClick(msg)
}

func (m *Model) switchMenuBar(msg tea.MouseMsg) {
	previous := m.openMenuTitle
	m.menu, m.openMenuTitle = nil, -1
	if i, onTitle := m.menuTitleAt(msg.X); onTitle && i != previous {
		m.openMenuBar(i)
	}
}

func (m *Model) shortcuts(keymaps ...map[string]string) map[string]string {
	shortcuts := map[string]string{}
	for i := len(keymaps) - 1; i >= 0; i-- {
		keys := slices.Sorted(maps.Keys(keymaps[i]))
		slices.Reverse(keys)
		for _, key := range keys {
			shortcuts[keymaps[i][key]] = key
		}
	}
	return shortcuts
}
