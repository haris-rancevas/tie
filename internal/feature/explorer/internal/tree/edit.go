package tree

import (
	"slices"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/feature/explorer/internal/tree/internal/listing"
)

// newItemRow is the path of the row a new file or folder is named in, since no real node has an empty path.
const newItemRow = ""

// edit names an item in its own row: a new one at the top of its folder, or one being renamed.
type edit struct {
	input    textinput.Model
	row      string
	parent   string
	dir      bool
	selected string
	answer   func(name string) tea.Msg
}

func newEdit(row, initial, selected string, answer func(name string) tea.Msg) *edit {
	input := textinput.New()
	input.Prompt = ""
	input.SetValue(initial)
	input.CursorEnd()
	input.Focus()

	return &edit{input: input, row: row, selected: selected, answer: answer}
}

func (m *tree) startEdit(e *edit) {
	if e.row == newItemRow && e.parent != m.root {
		m.expanded[e.parent] = true
	}

	m.edit = e
	m.selectPath(e.row)
}

func (m *tree) editing(n listing.Node) bool { return m.edit != nil && n.Path == m.edit.row }

// withNewItemRow puts the row being named first inside its folder.
func (m *tree) withNewItemRow(nodes []listing.Node) []listing.Node {
	if m.edit == nil || m.edit.row != newItemRow {
		return nodes
	}

	at, depth := 0, 0

	if i := slices.IndexFunc(nodes, func(n listing.Node) bool { return n.Path == m.edit.parent }); i >= 0 {
		at, depth = i+1, nodes[i].Depth+1
	}

	return slices.Insert(nodes, at, listing.Node{Path: newItemRow, Depth: depth, Dir: m.edit.dir})
}

func (m *Model) Editing() bool { return m.tree.edit != nil }

func (m *Model) editKey(msg tea.KeyMsg) tea.Msg {
	switch msg.Type {
	case tea.KeyEnter:
		return m.finishEdit(true)
	case tea.KeyEsc:
		return m.finishEdit(false)
	}

	m.tree.edit.input, _ = m.tree.edit.input.Update(msg)

	return nil
}

// finishEdit gives up on an empty name, like an IDE does.
func (m *Model) finishEdit(submit bool) tea.Msg {
	e := m.tree.edit
	m.tree.edit = nil
	m.tree.selectPath(e.selected)
	name := e.input.Value()

	if !submit || strings.TrimSpace(name) == "" {
		return nil
	}

	return e.answer(name)
}
