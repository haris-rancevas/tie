package window

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"tie/internal/feature/statusbar"
	"tie/internal/ui"
	"tie/internal/ui/overlay"
	"tie/internal/ui/theme"
)

func (m *Window) View() string {
	if m.W == 0 {
		return ""
	}

	p := m.Panes
	bodyH := m.bodyHeight()
	gap := lipgloss.NewStyle().Width(PaneGap).Height(bodyH).Render("")
	body := lipgloss.JoinHorizontal(lipgloss.Top, m.Tree.View(), gap, m.mainView())
	screen := lipgloss.JoinVertical(lipgloss.Left, m.MenuBarView(), "", body, "", m.FooterView())
	screen = m.withSettings(overlay.Draw(screen, p.Gap.View(), m.HandleX(), m.handleTop()))
	screen = m.Toast.Place(m.withOverlay(screen), m.W)

	if m.plainGlyphs != nil {
		screen = m.plainGlyphs(screen)
	}

	return theme.PaintBackground(m.fitRows(screen) + ansi.SetPointerShape(m.PointerName()))
}

func (m *Window) mainView() string {
	width, height := m.W-m.EditorX(), m.bodyHeight()

	if e := m.Docs.Current(); e != nil {
		e.ShowSuggestion(m.Docs.Assist.GhostText(e))
	}

	return lipgloss.NewStyle().Width(width).Height(height).MaxWidth(width).MaxHeight(height).Render(m.MainPane().View())
}

func (m *Window) FooterView() string {
	switch {
	case m.Prompt != nil:
		return m.Prompt.View(m.W)
	case m.Focus == FocusFind:
		return m.Panes.Find.View()
	}

	e := m.Docs.Current()
	state, color := m.Docs.Assist.State(e)
	context := statusbar.Context{Message: m.Status, Branch: m.GitBranch, Ahead: m.GitAhead, Behind: m.GitBehind, Changed: m.GitChanged, Server: state, Color: color}

	if e != nil {
		context.Editor = e
		context.RelativePath = m.Docs.Rel(e.Path)
	}

	m.Panes.Status.Update(context)

	return m.Panes.Status.View()
}

func (m *Window) fitRows(screen string) string {
	rows := strings.Split(screen, "\n")

	return strings.Join(rows[:max(0, min(len(rows), m.H))], "\n")
}

func (m *Window) MenuBarView() string {
	return m.Panes.Menu.View() + strings.Repeat(" ", PaneGap) + m.Docs.Tabs.View()
}

func (m *Window) UseX11PointerNames() { m.pointerNames = ui.X11PointerNames() }

func (m *Window) PointerName() string {
	if name, ok := m.pointerNames[m.Pointer]; ok {
		return name
	}

	return m.Pointer
}

func (m *Window) PointerAt(x, y int) string {
	if shape, modal := m.overlayPointer(x, y); modal {
		return shape
	}

	if pane := ui.PaneAt(m.ByPriority(), x, y); pane != nil {
		return pane.Pointer(x, y)
	}

	return ui.PointerDefault
}
