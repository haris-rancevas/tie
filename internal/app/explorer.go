package app

import (
	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/core/files"
	"tie/internal/feature/explorer"
	"tie/internal/feature/palette"
	"tie/internal/ui/confirm"
)

const (
	toggleHiddenAction = "toggleHidden"
	focusEditorAction  = "focusEditor"
)

func (m *Model) routeExplorer(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case explorer.OpenFile:
		return m.open(msg.Path, msg.Preview)
	case explorer.Created:
		return tea.Batch(m.Open(msg.Path), m.refreshGit())
	case explorer.Moved:
		return m.followMove(msg)
	case explorer.Deleted:
		m.status = ""

		return m.refreshGit()
	case explorer.Copy:
		return m.copyText(msg.Label, msg.Text, msg.X+sidebarPadding, msg.Y+treeTop)
	case explorer.Find:
		return m.openPaletteIn(palette.SearchPrefix, msg.Folder)
	}

	m.showExplorerRequest(msg)

	return nil
}

func (m *Model) showExplorerRequest(msg tea.Msg) {
	switch msg := msg.(type) {
	case explorer.Failed:
		m.status = msg.Err.Error()
	case explorer.Ask:
		m.ask(msg.Title, msg.Initial, func(name string) tea.Cmd { return m.routeExplorer(msg.Answer(name)) })
	case explorer.Menu:
		m.openExplorerMenu(msg)
	case explorer.Confirm:
		m.confirm = confirm.New(msg.Question, msg.Detail, msg.Items)
		m.confirm.Place(m.w, m.h)
	}
}

func (m *Model) openExplorerMenu(msg explorer.Menu) {
	if msg.Confirming {
		m.openMenu(msg.Items, nil, msg.Target, m.sidebarWidth()/2, msg.Y+treeTop)

		return
	}

	m.openMenu(msg.Items, m.shortcuts(m.cfg.Keymap.Tree), msg.Target, msg.X+sidebarPadding, msg.Y+treeTop)
}

func (m *Model) followMove(moved explorer.Moved) tea.Cmd {
	if moved.Replaced {
		m.closeTabsWithin(moved.To)
	}

	m.retargetTabs(moved.From, moved.To)

	return m.refreshGit()
}

func (m *Model) closeTabsWithin(path string) {
	for i := len(m.tabs.Editors) - 1; i >= 0; i-- {
		if _, inside := files.Moved(m.tabs.Editors[i].Path, path, path); inside {
			m.forget(m.tabs.Editors[i])
			m.tabs.Remove(i)
		}
	}

	m.setFocus(m.focus)
}

func (m *Model) retargetTabs(from, to string) {
	for _, e := range m.tabs.Editors {
		if moved, ok := files.Moved(e.Path, from, to); ok {
			m.lsp.Forget(e)
			e.Path = moved
		}
	}
}

func (m *Model) toggleHiddenFiles() {
	s := m.cfg.Settings
	s.ShowHiddenFiles = !s.ShowHiddenFiles
	m.applySettings(s)
}
