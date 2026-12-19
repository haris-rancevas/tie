package explorer

import (
	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/feature/explorer/internal/tree"
	"tie/internal/ui"
)

const Selected = tree.Selected

type (
	Run         = tree.Run
	Reveal      = tree.Reveal
	Refresh     = tree.Refresh
	Problems    = tree.Problems
	GitStatuses = tree.GitStatuses
	Ignored     = tree.Ignored
	OpenFile    = tree.OpenFile
	Created     = tree.Created
	Deleted     = tree.Deleted
	Failed      = tree.Failed
	Find        = tree.Find
	Moved       = tree.Moved
	Menu        = tree.Menu
	Confirm     = tree.Confirm
	Copy        = tree.Copy
)

func Runs(action string) bool { return tree.Runs(action) }

func (s *Model) Update(msg tea.Msg) ui.Reply {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return ui.Send(s.key(msg))
	case ui.Away:
		return ui.Send(s.model.Update(tree.Away(msg)))
	case tea.MouseMsg:
		return s.mouse(msg)
	}

	return ui.Send(s.model.Update(msg))
}

func (s *Model) key(msg tea.KeyMsg) tea.Msg {
	if s.Editing() {
		return s.model.Update(msg)
	}

	switch s.model.Action(msg.String()) {
	case focusEditorAction:
		return FocusEditor{}
	case toggleHiddenAction:
		return ToggleHidden{}
	}

	return s.model.Update(msg)
}

func (s *Model) mouse(msg tea.MouseMsg) ui.Reply {
	var focus []tea.Msg

	if ui.IsLeftClick(msg) {
		focus = append(focus, ui.TakeFocus{})
	}

	if !s.Owns(msg.X, msg.Y) {
		return ui.Send(append(focus, s.model.Update(tree.Away(msg)))...)
	}

	msg.X, msg.Y = msg.X-s.Area.X-s.inset, msg.Y-s.treeTop()

	return ui.Send(append(focus, s.model.Update(msg))...)
}
