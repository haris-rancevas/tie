package app

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"ide/internal/editor"
	"ide/internal/preview"
)

func (m *Model) togglePreview(e *editor.Model) tea.Cmd {
	m.previews.Toggle(e)
	return nil
}

func (m *Model) preview(e *editor.Model) *preview.Pane { return m.previews.For(e) }

func (m *Model) previewSwitch() string {
	return m.previews.Switch(m.activeEditor(), m.w, strings.Repeat(" ", barPadding+1))
}

func (m *Model) previewSwitchMouse(msg tea.MouseMsg) bool {
	return m.previews.SwitchMouse(msg, m.activeEditor())
}

func (m *Model) previewKey(p *preview.Pane, msg tea.KeyMsg) {
	p.Key(msg, m.activeEditor(), m.w-m.editorX(), m.bodyHeight())
}

func (m *Model) previewMouse(p *preview.Pane, msg tea.MouseMsg) {
	p.Mouse(msg, m.activeEditor(), m.w-m.editorX(), m.bodyHeight())
	m.focusEditorOnClick(msg)
}
