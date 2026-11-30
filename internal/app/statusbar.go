package app

import (
	"ide/internal/ui"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"ide/internal/editor"
	"ide/internal/statusbar"
)

func (m *Model) statusSources() map[string]statusbar.Source {
	active := m.activeEditor
	return map[string]statusbar.Source{
		"settings":    statusbar.Settings,
		"palette":     statusbar.Palette,
		"clock":       func() statusbar.Segment { return statusbar.Clock(m.now()) },
		"message":     func() statusbar.Segment { return statusbar.Plain(m.statusMessage()) },
		"gitBranch":   func() statusbar.Segment { return statusbar.Branch(m.gitBranch) },
		"lsp":         func() statusbar.Segment { return statusbar.Plain(m.lsp.Label(m.activeEditor())) },
		"file":        statusbar.ForEditor(active, func(e *editor.Model) statusbar.Segment { return statusbar.File(e, m.rel(e.Path)) }),
		"cursor":      statusbar.ForEditor(active, statusbar.Cursor),
		"diagnostics": statusbar.ForEditor(active, statusbar.Diagnostics),
		"language":    statusbar.ForEditor(active, statusbar.Language),
		"lineEnding":  statusbar.ForEditor(active, statusbar.LineEnding),
		"encoding":    statusbar.ForEditor(active, statusbar.Encoding),
	}
}

func (m *Model) statusBarView() string {
	return m.statusBar.View(m.w, m.cfg.Settings.StatusBar, m.statusSources())
}

func (m *Model) statusBarMouse(msg tea.MouseMsg) tea.Cmd {
	m.statusBar.Hover(msg.X)
	if action := m.statusBar.ActionAt(msg.X); ui.IsLeftClick(msg) && action != "" {
		return m.runAction(action)
	}
	return nil
}

func (m *Model) now() time.Time { return time.Now() }

func (m *Model) statusMessage() string {
	if m.status != "" {
		return m.status
	}
	return m.cursorDiagnostic()
}

func (m *Model) cursorDiagnostic() string {
	e := m.activeEditor()
	if e == nil {
		return ""
	}
	d, _ := e.DiagAt(e.Buf.Cursor.Row)
	return d.Message
}
