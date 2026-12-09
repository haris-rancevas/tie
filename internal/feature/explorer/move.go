package explorer

import (
	"errors"
	"fmt"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/core/files"
)

const (
	replaceItemQuestion = "Replace %s in %s?"
	replaceDetail       = "The one already there is deleted."
)

func (m *Model) replacePendingMove(string) tea.Msg {
	move := m.pendingMove
	m.pendingMove = itemMove{}

	return m.moveItem(move, true)
}

func (m *Model) moveItem(move itemMove, replace bool) tea.Msg {
	moved, err := files.MoveInto(move.from, move.into, replace)

	switch {
	case errors.Is(err, files.ErrExists):
		return m.askReplace(move)
	case err != nil:
		return Failed{Err: err}
	}

	return m.followMove(move.from, moved, replace)
}

func (m *Model) askReplace(move itemMove) tea.Msg {
	m.pendingMove = move
	question := fmt.Sprintf(replaceItemQuestion, filepath.Base(move.from), filepath.Base(move.into))

	return Confirm{Question: question, Detail: replaceDetail, Items: m.cfg.Menus.ConfirmReplace}
}

func (m *Model) followMove(from, to string, replaced bool) tea.Msg {
	m.tree.selectPath(to)

	return Moved{From: from, To: to, Replaced: replaced}
}
