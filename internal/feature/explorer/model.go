package explorer

import (
	tea "github.com/charmbracelet/bubbletea"

	"tie/config"
	"tie/internal/feature/explorer/internal/tree"
	"tie/internal/ui"
)

const (
	HeaderHeight       = 2
	focusEditorAction  = "focusEditor"
	toggleHiddenAction = "toggleHidden"
	folderNameOverrun  = "…"
)

type (
	FocusEditor  struct{}
	ToggleHidden struct{}
)

type Model struct {
	ui.Placed
	model   *tree.Model
	inset   int
	focused func() bool
}

func New(root string, cfg *config.Config, inset int, focused func() bool) *Model {
	return &Model{model: tree.New(root, cfg), inset: inset, focused: focused}
}

func (s *Model) SetArea(area ui.Area) {
	s.Placed.SetArea(area)
	s.model.SetSize(area.W-s.inset, area.H-HeaderHeight)
}

func (s *Model) Captures(msg tea.MouseMsg) bool { return s.model.Captures(msg) }

func (s *Model) treeTop() int { return s.Area.Y + HeaderHeight }

func (s *Model) Pointer(_, y int) string { return ui.HandIf(s.model.HasRowAt(y - s.treeTop())) }

func (s *Model) OpenDirs() []string { return s.model.OpenDirs() }

func (s *Model) DragPointer() (string, bool) {
	carrying, droppable := s.model.Carrying()

	return ui.DropPointer(droppable), carrying
}
