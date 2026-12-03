package app

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"tie/internal/editor"
	"tie/internal/langserver"
	"tie/internal/lsp"
	"tie/internal/theme"
	"tie/internal/ui"
)

// callKeys are the keys that open, move through or close a call's arguments.
const callKeys = "(,)"

type shownSignature struct {
	path string
	row  int
	help *lsp.Signature
}

func (m *Model) askSignature(e *editor.Model, msg tea.KeyMsg) tea.Cmd {
	if !m.cfg.Settings.ArgumentHints || msg.Type != tea.KeyRunes || len(msg.Runes) != 1 || !strings.ContainsRune(callKeys, msg.Runes[0]) {
		return nil
	}
	return m.lsp.SignatureHelp(e)
}

func (m *Model) showSignature(found *langserver.Signature) {
	e := m.activeEditor()
	if e == nil || e.Path != found.Path || found.Help == nil || !m.cfg.Settings.ArgumentHints {
		m.signature = nil
		return
	}
	m.signature = &shownSignature{found.Path, e.Buf.Cursor.Row, found.Help}
}

// placeSignature shows the call's signature above the cursor's line, the
// argument being typed highlighted, while the cursor stays on that line.
func (m *Model) placeSignature(screen string) string {
	e := m.activeEditor()
	if m.signature == nil || e == nil || e.Path != m.signature.path || e.Buf.Cursor.Row != m.signature.row {
		return screen
	}
	help := m.signature.help
	start, end := help.Active[0], help.Active[1]
	label := help.Label[:start] + lipgloss.NewStyle().Foreground(theme.Accent).Bold(true).Render(help.Label[start:end]) + help.Label[end:]
	box := theme.Modal().Padding(0, 1).Render(ansi.Truncate(label, m.w-signatureFrame, "…"))
	x, y := e.CursorScreen()
	top := editorTop + y - lipgloss.Height(box)
	if top < menuBarHeight {
		top = editorTop + y + 1
	}
	return ui.Overlay(screen, box, max(0, min(m.editorX()+x-signatureFrame/2, m.w-lipgloss.Width(box))), top)
}

const signatureFrame = 4
