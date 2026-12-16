package window

import (
	"strings"

	"github.com/charmbracelet/lipgloss"

	"tie/internal/feature/statusbar"
	"tie/internal/feature/tabs"
	"tie/internal/ui/media"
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
	screen = m.fitRows(m.Toast.Place(m.withOverlay(screen), m.W))

	return theme.PaintBackground(media.PlayVisible(screen))
}

func (m *Window) mainView() string {
	width, height := m.W-m.EditorX(), m.mainHeight()

	if e := m.Docs.Current(); e != nil {
		e.ShowSuggestion(m.Docs.Assist.GhostText(e))
	}

	main := lipgloss.NewStyle().Width(width).Height(height).MaxWidth(width).MaxHeight(height).Render(m.MainPane().View())

	return strings.Repeat(" ", tabs.ContentOffset) + m.Panes.Crumbs.View() + strings.Repeat("\n", breadcrumbsHeight) + main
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
	context := statusbar.Context{Message: m.Status, Branch: m.GitBranch, Ahead: m.GitAhead, Behind: m.GitBehind, Changed: m.GitChanged, Server: state, ServerName: m.Docs.Assist.Name(e), Color: color}

	if e != nil {
		context.Editor = e
		context.RelativePath = m.Docs.Rel(e.Path)

		if viewer := m.Docs.Viewer(e); viewer != nil {
			context.Media = viewer.Facts()
		}

		if m.Docs.Viewer(e) != nil || e.Buf.ReadOnly {
			context.Server = ""
		}

		if preview := m.Docs.Previews.For(e); preview != nil {
			context.LinkIcon, context.Link = preview.HoveredLink(e.Path)
		}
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
