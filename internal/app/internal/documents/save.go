package documents

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/feature/editor"
	"tie/internal/feature/explorer"
	"tie/internal/ui/confirm"
)

const (
	quitQuestion    = "Quit without saving?"
	savedFileMode   = 0o644
	savedFolderMode = 0o755
	closeQuestion   = "Save changes to %s?"
	closeDetail     = "Changes you don't save are lost."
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
	if err := write(e.Path, e.Buf.String()); err != nil {
		m.win.Status = "save failed: " + err.Error()

		return nil
	}

	e.Buf.MarkSaved()
	m.win.Status = ""

	return m.RefreshGit()
}

// write puts back the folders of a file deleted while it was open.
func write(path, text string) error {
	if err := os.MkdirAll(filepath.Dir(path), savedFolderMode); err != nil {
		return err
	}

	return os.WriteFile(path, []byte(text), savedFileMode)
}

func (m *Session) CloseTab(i int) {
	e := m.win.Docs.Tabs.Documents()[i]

	if !e.Buf.Dirty {
		m.closeTab(i)

		return
	}

	m.closing = e
	m.win.Confirm = confirm.New(fmt.Sprintf(closeQuestion, filepath.Base(e.Path)), closeDetail, m.win.Cfg.Menus.ConfirmClose)
	m.win.Confirm.Place(m.win.W, m.win.H)
}

func (m *Session) SaveAndClose() tea.Cmd {
	if m.closing == nil {
		return nil
	}

	cmd := m.Write(m.closing)

	if !m.closing.Buf.Dirty {
		m.CloseWithoutSaving()
	}

	return cmd
}

// CloseWithoutSaving does nothing unless a close is waiting, since a keymap can run it any time.
func (m *Session) CloseWithoutSaving() {
	if m.closing == nil {
		return
	}

	if i, open := m.win.Docs.Tabs.Find(m.closing.Path); open {
		m.closeTab(i)
	}

	m.closing = nil
}

func (m *Session) closeTab(i int) {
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
