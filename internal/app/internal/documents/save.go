package documents

import (
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/feature/editor"
	"tie/internal/feature/explorer"
	"tie/internal/ui/confirm"
)

const (
	quitQuestion   = "Quit without saving?"
	savedFileMode  = 0o644
	closeAction    = "close:"
	closeAgainNote = "unsaved changes — close again to discard"
)

func (m *Session) Save(e *editor.Model) tea.Cmd {
	if e.Buf.ReadOnly {
		m.win.Status = "read-only view, nothing to save"

		return nil
	}

	if m.win.Cfg.Settings.FormatOnSave {
		if cmd := m.win.Docs.Assist.FormatForSave(e, m.win.Cfg.Settings.TabWidth); cmd != nil {
			return cmd
		}
	}

	return m.Write(e)
}

func (m *Session) Write(e *editor.Model) tea.Cmd {
	if err := os.WriteFile(e.Path, []byte(e.Buf.String()), savedFileMode); err != nil {
		m.win.Status = "save failed: " + err.Error()

		return nil
	}

	e.Buf.Dirty, m.win.Status = false, ""

	return m.RefreshGit()
}

func (m *Session) guard(dirty bool, action, pending, msg string) bool {
	if !dirty || pending == action {
		return true
	}

	m.awaitingConfirmation, m.win.Status = action, msg

	return false
}

func (m *Session) CloseTab(i int, pending string) {
	e := m.win.Docs.Tabs.Documents()[i]

	if !m.guard(e.Buf.Dirty, closeAction+e.Path, pending, closeAgainNote) {
		return
	}

	m.win.Docs.CloseTab(i)
	m.win.Tree.Update(explorer.Problems(m.win.Docs.Assist.Problems()))
	m.win.SetFocus(m.win.Focus)
}

func (m *Session) Quit() tea.Cmd {
	var unsaved []string

	for _, e := range m.win.Docs.Tabs.Documents() {
		if e.Buf.Dirty {
			unsaved = append(unsaved, m.win.Docs.Rel(e.Path))
		}
	}

	if len(unsaved) == 0 {
		return tea.Quit
	}

	m.win.Confirm = confirm.New(quitQuestion, strings.Join(unsaved, ", "), m.win.Cfg.Menus.ConfirmQuit)
	m.win.Confirm.Place(m.win.W, m.win.H)

	return nil
}

func (m *Session) SaveAndQuit() tea.Cmd {
	for _, e := range m.win.Docs.Tabs.Documents() {
		if e.Buf.Dirty && !e.Buf.ReadOnly {
			m.Write(e)
		}
	}

	if m.anyDirty() {
		return nil
	}

	return tea.Quit
}

func (m *Session) anyDirty() bool {
	for _, t := range m.win.Docs.Tabs.Documents() {
		if t.Buf.Dirty {
			return true
		}
	}

	return false
}
