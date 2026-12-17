package window

import (
	"github.com/charmbracelet/x/ansi"

	"tie/internal/ui"
	"tie/internal/ui/media"
)

const (
	pointerHand    = "pointer"
	pointerDefault = "default"
	pointerResize  = "ew-resize"
)

// StartPointer resets the terminal's pointer; until then FollowPointer writes nothing, so tests stay quiet.
func (m *Window) StartPointer() {
	m.pointer = pointerDefault
	media.Screen().WriteString(ansi.SetPointerShape(pointerDefault))
}

// FollowPointer turns the pointer into a hand over anything a click acts on, writing the shape only when it changes.
func (m *Window) FollowPointer(x, y int) {
	if shape := m.PointerAt(x, y); m.pointer != "" && shape != m.pointer {
		m.pointer = shape
		media.Screen().WriteString(ansi.SetPointerShape(shape))
	}
}

func (m *Window) PointerAt(x, y int) string {
	switch {
	case m.Palette == nil && m.Menu == nil && m.Settings == nil && m.Confirm == nil && m.Panes.Gap.ResizesAt(x, y):
		return pointerResize
	case m.clickableAt(x, y):
		return pointerHand
	}

	return pointerDefault
}

func (m *Window) clickableAt(x, y int) bool {
	switch {
	case m.Palette != nil, m.Prompt != nil:
		return false
	case m.Menu != nil:
		return m.Menu.HasItemAt(x, y)
	case m.Settings != nil:
		return m.Settings.ClickableAt(x, y)
	case m.Confirm != nil:
		return m.Confirm.HasButtonAt(x, y)
	}

	pane, clickable := ui.PaneAt(m.ByPriority(), x, y).(ui.Clickable)

	return clickable && pane.ClickableAt(x, y)
}
