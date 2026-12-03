package app

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/ui"
)

const (
	findGap      = "   "
	findArrowGap = "  "
	noMatches    = "No matches"
)

type findArrows struct{ previous, next ui.Span }

// findStep moves to the next or previous match in whatever the tab shows: its preview or its code.
func (m *Model) findStep(back bool) {
	e := m.activeEditor()
	if p := m.preview(e); p != nil {
		p.Find(m.find, back, e, m.w-m.editorX(), m.bodyHeight())
		return
	}
	e.FindNext(m.find, back)
}

func (m *Model) findPosition() (current, total int) {
	e := m.activeEditor()
	if p := m.preview(e); p != nil {
		return p.MatchPosition(m.find)
	}
	start, _, selected := e.Buf.Selection()
	if !selected {
		return 0, e.Buf.CountMatches(m.find)
	}
	return e.Buf.MatchPosition(m.find, start)
}

func (m *Model) findCount() string {
	current, total := m.findPosition()
	switch {
	case total == 0:
		return noMatches
	case current == 0:
		return fmt.Sprintf("%d %s", total, plural(total, "match", "matches"))
	}
	return fmt.Sprintf("%d of %d", current, total)
}

func (m *Model) findArrowAt(x int) (back, on bool) {
	switch {
	case m.findArrows.previous.Contains(x):
		return true, true
	case m.findArrows.next.Contains(x):
		return false, true
	}
	return false, false
}

func (m *Model) findBarMouse(msg tea.MouseMsg) {
	if back, on := m.findArrowAt(msg.X); on && ui.IsLeftClick(msg) {
		m.findStep(back)
	}
}
