package routing

import (
	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/app/internal/window"
	"tie/internal/app/layout"
	"tie/internal/feature/breadcrumbs"
	"tie/internal/feature/editor"
	"tie/internal/feature/explorer"
	"tie/internal/feature/find"
	"tie/internal/feature/menubar"
	"tie/internal/feature/preview"
	"tie/internal/feature/statusbar"
	"tie/internal/feature/tabs"
	"tie/internal/ui"
	"tie/internal/ui/media"
)

func (m *Model) routeBars(msg tea.Msg) (tea.Cmd, bool) {
	switch msg := msg.(type) {
	case layout.Resize:
		m.ResizeSidebar(msg)
	case menubar.OpenMenu:
		m.openMenuBar(msg.Index, msg.X)
	case breadcrumbs.Browse:
		m.browse(msg.Folder, msg.X, msg.Y)
	case breadcrumbs.Reveal:
		m.Tree.Update(explorer.Reveal{Path: msg.Folder})
		m.SetFocus(window.FocusTree)
	case menubar.OpenPalette:
		return m.openPalette(""), true
	case tabs.Picked:
		m.SetFocus(window.FocusEditor)
	case statusbar.Run:
		return m.RunAction(msg.Action), true
	case find.Result:
		m.RunFindAction(msg)
	default:
		return nil, false
	}

	return nil, true
}

func (m *Model) routeMain(msg tea.Msg) (tea.Cmd, bool) {
	e := m.Docs.Current()

	switch msg := msg.(type) {
	case editor.Hover:
		return m.Docs.Assist.HoverAt(e, msg.Pos, msg.X, msg.Y, m.Cfg.Settings.HoverDelay()), true
	case editor.HoverOff:
		m.ClearHover()
	case editor.Definition:
		return m.definition(e, msg.Pos), true
	case editor.Typed:
		return m.Docs.Assist.AfterTyping(e, msg.Key), true
	case preview.CopyCode:
		m.Session.CopyQuietly(msg.Code)
	case preview.Follow:
		return m.Session.Open(msg.Target), true
	case preview.External:
		m.Session.OpenExternal(msg.Target)
	case media.OpenElsewhere:
		m.Session.OpenExternal(msg.Path)
	default:
		return nil, false
	}

	return nil, true
}

func (m *Model) focusOn(pane ui.Pane) {
	if pane == ui.Pane(m.Tree) {
		m.SetFocus(window.FocusTree)
	} else {
		m.SetFocus(window.FocusEditor)
	}
}

func (m *Model) switchMenuBar(msg tea.MouseMsg) {
	m.Menu = nil
	m.handle(m.Panes.Menu, m.MenuBar.Update(menubar.Switch{X: msg.X}))
}

func (m *Model) confirmKey(msg tea.KeyMsg) tea.Cmd {
	return m.closeConfirmIfDone(m.Confirm.Key(msg))
}

func (m *Model) confirmMouse(msg tea.MouseMsg) tea.Cmd {
	return m.closeConfirmIfDone(m.Confirm.Mouse(msg))
}

func (m *Model) closeConfirmIfDone(action string, done bool) tea.Cmd {
	if !done {
		return nil
	}

	m.Confirm = nil

	return m.RunAction(action)
}
