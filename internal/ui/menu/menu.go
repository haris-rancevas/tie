package menu

import (
	"github.com/charmbracelet/lipgloss"

	"tie/config"
)

const (
	sidePadding    = 2
	minShortcutGap = 4
	checkWidth     = 3
	// T3 pads its menus by 4px, well under a row.
	paddingRows = 0
	// FrameRows is the border and padding around the items.
	FrameRows = 2 + 2*paddingRows
)

type Model struct {
	items     []config.MenuItem
	shortcuts map[string]string
	checked   map[string]bool
	cursor    int
	top       int
	maxRows   int
	X, Y      int
}

func New(items []config.MenuItem, shortcuts map[string]string, x, y int) *Model {
	return &Model{items: items, shortcuts: shortcuts, X: x, Y: y, cursor: -1}
}

func (m *Model) SetMaxRows(rows int) {
	if max(1, rows) == m.maxRows {
		return
	}

	m.maxRows = max(1, rows)
	m.reveal()
}

func (m *Model) Cursor() int { return m.cursor }

func (m *Model) SetCursor(i int) {
	if i >= 0 && i < len(m.items) {
		m.cursor = i
		m.reveal()
	}
}

func (m *Model) visibleRows() int {
	if m.maxRows == 0 {
		return len(m.items)
	}

	return min(m.maxRows, len(m.items))
}

func (m *Model) reveal() {
	m.top = max(0, min(m.top, m.cursor))
	m.top = max(m.top, m.cursor-m.visibleRows()+1)
}

func (m *Model) scroll(step int) {
	m.top = max(0, min(m.top+step, len(m.items)-m.visibleRows()))
}

func (m *Model) SetChecked(checked map[string]bool) { m.checked = checked }

func (m *Model) IsToggle(action string) bool {
	_, toggle := m.checked[action]

	return toggle
}

func (m *Model) hasToggles() bool {
	for _, item := range m.items {
		if m.IsToggle(item.Action) {
			return true
		}
	}

	return false
}

func (m *Model) checkColumn() int {
	if m.hasToggles() {
		return checkWidth
	}

	return 0
}

func (m *Model) innerWidth() int {
	width := 0

	for _, item := range m.items {
		width = max(width, lipgloss.Width(item.Label)+m.shortcutWidth(item))
	}

	return width + m.checkColumn() + 2*sidePadding
}

func (m *Model) Width() int  { return m.innerWidth() + 2 }
func (m *Model) Height() int { return m.visibleRows() + FrameRows }
