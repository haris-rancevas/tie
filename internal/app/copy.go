package app

import tea "github.com/charmbracelet/bubbletea"

const (
	copiedCode         = "Copied code"
	copiedRelativePath = "Copied relative path"
	copiedBranch       = "Copied branch name"
	copyFailed         = "copy failed: "
	statusBarRows      = 1
	footerItemInset    = 1
)

func (m *Model) statusBarY() int { return m.h - statusBarRows }

func (m *Model) copyText(label, text string, x, y int) tea.Cmd {
	if err := m.clip.WriteAll(text); err != nil {
		m.status = copyFailed + err.Error()

		return nil
	}

	return m.toast.Show(label, x, y)
}

func (m *Model) copyFromFooter(label, text, action string) tea.Cmd {
	span, shown := m.statusBar.SpanOf(action)

	if !shown {
		return m.copyText(label, text, barPadding, m.statusBarY())
	}

	return m.copyText(label, text, span.Start+footerItemInset, m.statusBarY())
}
