package routing

import (
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/app/internal/window"
	"tie/internal/core/buffer"
	"tie/internal/feature/explorer"
	"tie/internal/feature/menubar"
	"tie/internal/feature/palette"
	"tie/internal/feature/settings"
)

func (m *Model) dialogKey(msg tea.KeyMsg) (tea.Cmd, bool) {
	switch {
	case m.Confirm != nil:
		return m.confirmKey(msg), true
	case m.Menu != nil:
		return m.menuKey(msg), true
	case m.Palette != nil:
		return m.paletteInput(msg), true
	case m.Prompt != nil:
		return m.promptKey(msg), true
	case m.Tree.Editing():
		return m.handle(m.Tree, m.Tree.Update(msg)), true
	case m.Focus == window.FocusFind:
		p := m.Panes.Find

		return m.handle(p, p.Update(msg)), true
	case m.Settings != nil && m.Settings.Recording():
		return m.UpdateSettings(msg), true
	}

	return nil, false
}

func (m *Model) overlayMouse(msg tea.MouseMsg) (tea.Cmd, bool) {
	switch {
	case m.Confirm != nil:
		return m.confirmMouse(msg), true
	case m.Menu != nil && m.isMenuBarClick(msg):
		m.switchMenuBar(msg)

		return nil, true
	case m.Menu != nil:
		return m.menuMouse(msg), true
	case m.Palette != nil:
		return m.paletteInput(msg), true
	case m.Settings != nil:
		return m.UpdateSettings(msg), true
	}

	return nil, false
}

func (m *Model) paletteInput(msg tea.Msg) tea.Cmd {
	chosen, done, cmd := m.Palette.Update(msg)

	if !done {
		return cmd
	}

	m.Palette = nil
	m.MenuBar.Update(menubar.Closed{})

	return m.runPaletteEntry(chosen)
}

func (m *Model) runPaletteEntry(e palette.Entry) tea.Cmd {
	switch {
	case e.Path != "":
		opened := m.Session.Open(filepath.Join(m.Root, e.Path))

		if e.Line > 0 {
			m.goTo(e.Line, e.Col)
		}

		return opened
	case e.Action != "":
		m.explorerTarget = explorer.Selected

		return m.RunAction(e.Action)
	case e.Buffer != "":
		return m.Session.Open(filepath.Join(m.Root, e.Buffer))
	case e.Setting != "":
		before := m.Cfg.Settings
		m.ApplySettings(settings.With(m.SupportedSettingsConfig(), e.Setting, e.Value))

		return window.RepaintIfRecolored(before, m.Cfg.Settings)
	case e.Line > 0:
		m.goTo(e.Line, e.Col)
	}

	return nil
}

func (m *Model) goTo(line, utf16Col int) {
	if e := m.Docs.Current(); e != nil {
		row := line - 1
		e.GoTo(buffer.Pos{Row: row, Col: e.Buf.RuneCol(row, utf16Col)})
		m.SetFocus(window.FocusEditor)
	}
}
