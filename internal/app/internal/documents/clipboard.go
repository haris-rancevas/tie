package documents

import (
	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/app/internal/window"
	"tie/internal/feature/editor"
)

const (
	CopiedRelativePath = "Copied relative path"
	CopiedBranch       = "Copied branch name"
	copyFailed         = "copy failed: "
	CopyBranchAction   = "copyBranch"
	CopyFilePathAction = "copyFilePath"
	footerItemInset    = 1
)

func (m *Session) Paste(e *editor.Model) {
	s, err := m.win.Clip.ReadAll()

	if err != nil {
		m.win.Status = "paste failed: " + err.Error()

		return
	}

	e.Buf.Insert(s)
}

func (m *Session) Copy(ed *editor.Model, cut bool) {
	s := ed.Buf.SelectedText()

	if p := m.win.Docs.Previews.For(ed); p != nil {
		s, cut = p.SelectedText(), false
	}

	if s == "" {
		return
	}

	if err := m.win.Clip.WriteAll(s); err != nil {
		m.win.Status = copyFailed + err.Error()

		return
	}

	if cut {
		ed.Buf.DeleteSelection()
	}
}

func (m *Session) CopyText(label, text string, x, y int) tea.Cmd {
	if !m.CopyQuietly(text) {
		return nil
	}

	return m.win.Toast.Show(label, x, y)
}

func (m *Session) CopyQuietly(text string) bool {
	if err := m.win.Clip.WriteAll(text); err != nil {
		m.win.Status = copyFailed + err.Error()

		return false
	}

	return true
}

func (m *Session) CopyFromFooter(label, text, action string) tea.Cmd {
	x := m.win.Panes.Status.Anchor(action)

	if x == 0 {
		return m.CopyText(label, text, window.BarPadding, m.win.StatusBarY())
	}

	return m.CopyText(label, text, x+footerItemInset, m.win.StatusBarY())
}
