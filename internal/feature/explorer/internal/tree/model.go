package tree

import (
	tea "github.com/charmbracelet/bubbletea"

	"tie/config"
	"tie/internal/core/files"
	"tie/internal/ui"
)

type Model struct {
	tree        *tree
	cfg         *config.Config
	trashDir    string
	clicks      ui.DoubleClick
	pendingMove itemMove
}

func New(root string, cfg *config.Config) *Model {
	t := newTree(root, cfg.Settings.ShowHiddenFiles, cfg.Keymap.Tree)
	t.showIgnored = cfg.Settings.ShowIgnored

	return &Model{tree: t, cfg: cfg, trashDir: files.TrashDir()}
}

func (m *Model) SetSize(w, h int) { m.tree.setSize(w, h) }

func (m *Model) View(focused bool) string { return m.tree.view(focused) }

func (m *Model) OpenDirs() []string { return m.tree.openDirs() }

func (m *Model) HasRowAt(y int) bool { return m.tree.nodeAt(y) >= 0 }

func (m *Model) Carrying() (carrying, droppable bool) {
	return m.tree.dragMoved(), m.tree.canDrop()
}

func (m *Model) Captures(msg tea.MouseMsg) bool {
	return m.tree.dragging() && !ui.IsClick(msg) && !ui.IsWheel(msg) && !ui.IsPointerMove(msg)
}

func (m *Model) Update(msg tea.Msg) tea.Msg {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return m.key(msg)
	case tea.MouseMsg:
		return m.mouse(msg)
	case Away:
		return m.away(tea.MouseMsg(msg))
	case Run:
		return m.run(msg.Action, msg.Target)
	}

	m.updateState(msg)

	return nil
}

func (m *Model) updateState(msg tea.Msg) {
	switch msg := msg.(type) {
	case Problems:
		m.tree.setProblems(msg)
	case GitStatuses:
		m.tree.setGitStatuses(msg)
	case Ignored:
		m.tree.setIgnored(msg)
	case Reveal:
		m.tree.active = msg.Path
		m.tree.reveal(msg.Path)
	case Refresh:
		m.refresh()
	}
}

func (m *Model) refresh() {
	m.tree.showHidden, m.tree.showIgnored = m.cfg.Settings.ShowHiddenFiles, m.cfg.Settings.ShowIgnored
	m.tree.setKeymap(m.cfg.Keymap.Tree)
	m.tree.refresh()
}

func (m *Model) key(msg tea.KeyMsg) tea.Msg {
	pressed := msg.String()

	if run, ok := itemActions[m.Action(pressed)]; ok {
		return run(m, m.tree.currentPath())
	}

	return openFile(m.tree.key(pressed), false)
}

func openFile(path string, preview bool) tea.Msg {
	if path == "" {
		return nil
	}

	return OpenFile{Path: path, Preview: preview}
}

func (m *Model) Root() string { return m.tree.root }

func (m *Model) Action(key string) string { return m.cfg.Keymap.Tree[key] }
