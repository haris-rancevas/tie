package routing

import (
	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/app/internal/window"
	"tie/internal/core/files"
	"tie/internal/feature/explorer"
	"tie/internal/feature/palette"
	"tie/internal/ui/confirm"
)

func (m *Model) routeExplorer(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case explorer.OpenFile:
		return m.Session.OpenFile(msg.Path, msg.Preview)
	case explorer.Created:
		return tea.Batch(m.Session.Open(msg.Path), m.Session.RefreshGit())
	case explorer.Moved:
		return m.followMove(msg)
	case explorer.Deleted:
		m.Status = ""

		return m.Session.RefreshGit()
	case explorer.Copy:
		return m.Session.CopyText(msg.Label, msg.Text, msg.X+window.SidebarPadding, msg.Y+window.TreeTop)
	case explorer.Find:
		return m.OpenPaletteIn(palette.SearchPrefix, msg.Folder)
	}

	m.showExplorerRequest(msg)

	return nil
}

func (m *Model) showExplorerRequest(msg tea.Msg) {
	switch msg := msg.(type) {
	case explorer.Failed:
		m.Status = msg.Err.Error()
	case explorer.Ask:
		m.ask(msg.Title, msg.Initial, func(name string) tea.Cmd { return m.routeExplorer(msg.Answer(name)) })
	case explorer.Menu:
		m.openExplorerMenu(msg)
	case explorer.FocusEditor:
		m.SetFocus(window.FocusEditor)
	case explorer.ToggleHidden:
		m.toggleHiddenFiles()
	case explorer.Confirm:
		m.Confirm = confirm.New(msg.Question, msg.Detail, msg.Items)
		m.Confirm.Place(m.W, m.H)
	}
}

func (m *Model) openExplorerMenu(msg explorer.Menu) {
	if msg.Confirming {
		m.openMenu(msg.Items, nil, msg.Target, m.SidebarWidth()/2, msg.Y+window.TreeTop)

		return
	}

	m.openMenu(msg.Items, shortcuts(m.Cfg.Keymap.Tree), msg.Target, msg.X+window.SidebarPadding, msg.Y+window.TreeTop)
}

func (m *Model) followMove(moved explorer.Moved) tea.Cmd {
	if moved.Replaced {
		m.closeTabsWithin(moved.To)
	}

	m.Docs.RetargetTabs(moved.From, moved.To)

	return m.Session.RefreshGit()
}

func (m *Model) closeTabsWithin(path string) {
	docs := m.Docs.Tabs.Documents()

	for i := len(docs) - 1; i >= 0; i-- {
		if _, inside := files.Moved(docs[i].Path, path, path); inside {
			m.Docs.CloseTab(i)
		}
	}

	m.SetFocus(m.Focus)
}

func (m *Model) toggleHiddenFiles() {
	s := m.Cfg.Settings
	s.ShowHiddenFiles = !s.ShowHiddenFiles
	m.ApplySettings(s)
}
