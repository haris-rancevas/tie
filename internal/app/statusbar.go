package app

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"ide/internal/editor"
	"ide/internal/icons"
	"ide/internal/lsp"
	"ide/internal/theme"
)

type segment struct {
	text   string
	action string
	style  lipgloss.Style
}

type statusArea struct {
	area   tabArea
	action string
}

var segments = map[string]func(m *Model) segment{
	"settings":    func(m *Model) segment { return segment{icons.UI().Settings, "settings", theme.Status} },
	"file":        (*Model).fileSegment,
	"cursor":      withActiveEditor(cursorSegment),
	"diagnostics": withActiveEditor(diagnosticsSegment),
	"message":     func(m *Model) segment { return plain(m.statusMessage()) },
	"gitBranch":   func(m *Model) segment { return plain(branchLabel(m.gitBranch)) },
	"lsp":         func(m *Model) segment { return plain(m.serverState()) },
	"language":    withActiveEditor(func(e *editor.Model) segment { return plain(e.Language()) }),
	"lineEnding":  withActiveEditor(lineEndingSegment),
	"encoding":    withActiveEditor(func(*editor.Model) segment { return plain("UTF-8") }),
	"palette": func(m *Model) segment {
		return segment{icons.Label(icons.UI().Palette, "Palette"), "palette", theme.StatusMuted}
	},
	"clock": func(m *Model) segment { return plain(icons.Label(icons.UI().Clock, m.now().Format("15:04"))) },
}

func plain(text string) segment {
	return segment{text: text, style: theme.StatusMuted.Foreground(theme.Muted)}
}

func withActiveEditor(f func(e *editor.Model) segment) func(m *Model) segment {
	return func(m *Model) segment {
		if e := m.activeEditor(); e != nil {
			return f(e)
		}
		return segment{}
	}
}

func (m *Model) fileSegment() segment {
	e := m.activeEditor()
	if e == nil {
		return segment{}
	}
	return plain(icons.Label(icons.For(e.Path, false, false).Glyph, m.rel(e.Path)) + unsavedMark(e.Buf.Dirty) + readOnlyMark(e.Buf.ReadOnly))
}

func readOnlyMark(readOnly bool) string {
	if readOnly {
		return " [RO]"
	}
	return ""
}

func cursorSegment(e *editor.Model) segment {
	c := e.Buf.Cursor
	return plain(fmt.Sprintf("Ln %d, Col %d", c.Row+1, c.Col+1))
}

func diagnosticsSegment(e *editor.Model) segment {
	errors, warnings := e.ProblemCounts()
	if errors+warnings == 0 {
		return segment{}
	}
	return segment{icons.Label(icons.UI().Errors, fmt.Sprint(errors)) + " " + icons.Label(icons.UI().Warnings, fmt.Sprint(warnings)), "nextDiagnostic", theme.StatusMuted}
}

func lineEndingSegment(e *editor.Model) segment {
	label := "LF"
	if e.Buf.UsesCRLF() {
		label = "CRLF"
	}
	return segment{label, "toggleLineEnding", theme.StatusMuted}
}

func branchLabel(branch string) string {
	if branch == "" {
		return ""
	}
	return icons.Label(icons.UI().Branch, branch)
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
	serverUnavailable: "unavailable",
}

func (m *Model) serverState() string {
	e := m.activeEditor()
	if e == nil {
		return ""
	}
	srv, ok := lsp.ForPath(e.Path)
	status := m.lsp.servers[srv.ID].status
	label, known := serverStateLabels[status]
	switch status {
	case serverStarting:
		label, known = m.spinner.View(), true
	case serverRunning:
		label, known = theme.StatusMuted.Foreground(theme.Success).Render("●"), true
	}
	if !ok || !known {
		return ""
	}
	return srv.Cmd[0] + " " + label
}

func (m *Model) renderSegments(names []string, x int) (string, []statusArea) {
	var out strings.Builder
	var areas []statusArea
	for _, name := range names {
		provide, known := segments[name]
		if !known {
			continue
		}
		seg := provide(m)
		if seg.text == "" {
			continue
		}
		rendered := seg.style.Render(" " + seg.text + " ")
		areas = append(areas, statusArea{tabArea{x, x + lipgloss.Width(rendered)}, seg.action})
		out.WriteString(rendered)
		x += lipgloss.Width(rendered)
	}
	return out.String(), areas
}

func (m *Model) statusBarView() string {
	layout := m.cfg.Settings.StatusBar
	left, leftAreas := m.renderSegments(layout.Left, barPadding)
	left = theme.StatusMuted.Render(strings.Repeat(" ", barPadding)) + left
	rightWidth := lipgloss.Width(m.rightSegments())
	right, rightAreas := m.renderSegments(layout.Right, max(lipgloss.Width(left), m.w-rightWidth))
	gap := theme.StatusMuted.Render(strings.Repeat(" ", max(0, m.w-lipgloss.Width(left)-rightWidth)))
	m.statusAreas = append(leftAreas, rightAreas...)
	return lipgloss.NewStyle().MaxWidth(m.w).Render(left + gap + right)
}

func (m *Model) rightSegments() string {
	right, _ := m.renderSegments(m.cfg.Settings.StatusBar.Right, 0)
	return right
}

func (m *Model) statusBarMouse(msg tea.MouseMsg) tea.Cmd {
	if !isLeftClick(msg) {
		return nil
	}
	for _, s := range m.statusAreas {
		if s.area.contains(msg.X) && s.action != "" {
			return m.runAction(s.action)
		}
	}
	return nil
}

func (m *Model) now() time.Time { return time.Now() }
