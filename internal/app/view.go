package app

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"ide/internal/icons"
	"ide/internal/lsp"
	"ide/internal/theme"
)

const help = "F2 settings  ^F find  ^S save  ^B tree  ^] tab  ^W close  ^Q quit"

func (m *Model) View() string {
	if m.w == 0 {
		return ""
	}
	bodyH := m.h - 1
	sidebar := lipgloss.NewStyle().
		Width(m.sidebarWidth()).Height(bodyH).MaxHeight(bodyH).
		BorderRight(true).BorderStyle(lipgloss.NormalBorder()).BorderForeground(theme.Border).
		Render(m.tree.View(m.focus == focusTree))
	main := lipgloss.NewStyle().Width(m.w - m.editorX()).Height(bodyH).MaxWidth(m.w - m.editorX()).MaxHeight(bodyH).
		Render(m.mainView(bodyH))
	screen := lipgloss.JoinVertical(lipgloss.Left, lipgloss.JoinHorizontal(lipgloss.Top, sidebar, main), m.statusView())
	if m.settings != nil {
		return m.placeSettings(screen)
	}
	if m.hover.popup != "" {
		return m.placePopup(screen)
	}
	return screen
}

func (m *Model) mainView(bodyH int) string {
	e := m.activeEditor()
	if e == nil {
		m.tabAreas = nil
		return lipgloss.Place(m.w-m.editorX(), bodyH, lipgloss.Center, lipgloss.Center,
			theme.Gutter.Render("No file open\n\nClick a file in the explorer\n\n"+help))
	}
	return m.tabBar() + "\n" + e.View(m.focus != focusTree)
}

func (m *Model) tabBar() string {
	width := m.w - m.editorX()
	labels := make([]string, len(m.tabs))
	for i := range m.tabs {
		labels[i] = m.tabLabel(i)
	}
	m.tabAreas = make([]tabArea, len(m.tabs))
	var bar strings.Builder
	x := 0
	for i := firstVisibleTab(labels, m.active, width); i < len(labels) && x+lipgloss.Width(labels[i]) <= width; i++ {
		w := lipgloss.Width(labels[i])
		m.tabAreas[i] = tabArea{x, x + w}
		bar.WriteString(labels[i])
		x += w
	}
	return bar.String() + theme.TabBar.Render(strings.Repeat(" ", width-x))
}

func (m *Model) tabLabel(i int) string {
	t := m.tabs[i]
	style, bg := theme.Tab, lipgloss.TerminalColor(theme.PanelBg)
	if i == m.active {
		style, bg = theme.TabActive, theme.Bg
	}
	icon := icons.For(t.Path, false, false).Render(bg)
	return style.Render(" ") + icon + style.Render(" "+filepath.Base(t.Path)+" "+closeMark(t.Buf.Dirty)+" ")
}

func closeMark(dirty bool) string {
	if dirty {
		return "●"
	}
	return "×"
}

func firstVisibleTab(labels []string, active, width int) int {
	first, used := active, lipgloss.Width(labels[active])
	for first > 0 && used+lipgloss.Width(labels[first-1]) <= width {
		first--
		used += lipgloss.Width(labels[first])
	}
	return first
}

func (m *Model) statusView() string {
	if m.focus == focusFind {
		return m.findPromptView()
	}
	left := theme.Status.Render(settingsBadge) + m.statusSegment(m.fileInfo()) + m.statusSegment(m.serverState()) + m.statusSegment(m.statusMessage())
	right := theme.StatusMuted.Render(help + " ")
	gap := theme.StatusMuted.Render(strings.Repeat(" ", max(0, m.w-lipgloss.Width(left)-lipgloss.Width(right))))
	return lipgloss.NewStyle().MaxWidth(m.w).Render(left + gap + right)
}

func (m *Model) findPromptView() string {
	count := m.activeEditor().Buf.CountMatches(m.find)
	text := fmt.Sprintf(" Find: %s█   %d %s   enter/↓ next  ↑ prev  esc close", m.find, count, plural(count, "match", "matches"))
	return theme.Prompt.Width(m.w).MaxWidth(m.w).Render(text)
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

func (m *Model) statusSegment(text string) string {
	if text == "" {
		return ""
	}
	return theme.StatusMuted.Render(" " + text + " ")
}

func (m *Model) fileInfo() string {
	e := m.activeEditor()
	if e == nil {
		return ""
	}
	c := e.Buf.Cursor
	return fmt.Sprintf("%s%s  Ln %d, Col %d", m.rel(e.Path), dirtyDot(e.Buf.Dirty), c.Row+1, c.Col+1)
}

func dirtyDot(dirty bool) string {
	if dirty {
		return " ●"
	}
	return ""
}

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

var serverStateLabels = map[serverStatus]string{
	serverStarting:    "starting…",
	serverRunning:     "✓",
	serverUnavailable: "unavailable",
}

func (m *Model) serverState() string {
	e := m.activeEditor()
	if e == nil {
		return ""
	}
	srv, ok := lsp.ForPath(e.Path)
	label, known := serverStateLabels[m.lsp.servers[srv.ID].status]
	if !ok || !known {
		return ""
	}
	return srv.Cmd[0] + " " + label
}
