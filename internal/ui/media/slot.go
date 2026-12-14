package media

import (
	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/ui"
)

const playPauseKey = " "

type Slot struct {
	ui.Placed
	current func() *Viewer
}

func NewSlot(current func() *Viewer) *Slot { return &Slot{current: current} }

func (s *Slot) Update(msg tea.Msg) ui.Reply {
	if key, ok := msg.(tea.KeyMsg); ok && key.String() == playPauseKey {
		return ui.Run(s.current().TogglePlay())
	}

	return ui.Reply{}
}

func (s *Slot) View() string { return s.current().View(s.Area.W, s.Area.H) }

func (s *Slot) Pointer(int, int) string { return ui.PointerDefault }
