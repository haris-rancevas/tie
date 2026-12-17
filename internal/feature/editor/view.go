package editor

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"tie/internal/ui/fade"

	"tie/internal/core/buffer"
	"tie/internal/core/diag"
	"tie/internal/core/git"
	"tie/internal/feature/editor/internal/minimap"
	"tie/internal/ui/theme"
)

func (p *Pane) View() string {
	e := p.current()

	if e == nil {
		return lipgloss.Place(p.Area.W, p.Area.H, lipgloss.Center, lipgloss.Center, theme.Gutter.Render(emptyText))
	}

	_, cursorRow := e.CursorScreen()

	return e.withMinimap(fade.Rows(e.View(p.focused()), e.screen.HiddenAbove(), e.screen.HiddenBelow(), cursorRow))
}

func (m *Model) withMinimap(view string) string {
	if !m.screen.MinimapShown() {
		return view
	}

	rows := m.screen.MinimapView("minimap:" + m.Path)
	lines := strings.Split(view, "\n")
	textEnd := m.screen.GutterWidth() + m.screen.TextWidth()
	blank := strings.Repeat(" ", minimap.Cols)

	for y, line := range lines {
		cells := blank

		if y < len(rows) {
			cells = rows[y]
		}

		lines[y] = line + strings.Repeat(" ", max(0, textEnd-ansi.StringWidth(line))+minimap.Gap) + cells
	}

	return strings.Join(lines, "\n")
}

func (m *Model) GoTo(p buffer.Pos) { m.screen.GoTo(p) }

func (m *Model) SetSize(w, h int) { m.screen.SetSize(w, h) }

func (m *Model) GutterWidth() int { return m.screen.GutterWidth() }

func (m *Model) CursorScreen() (x, y int) { return m.screen.CursorScreen() }

func (m *Model) ProblemCount() diag.ProblemCount { return m.screen.ProblemCount() }

func (m *Model) ProblemsAt(p buffer.Pos) []diag.Diag { return m.screen.ProblemsAt(p) }

func (m *Model) View(focused bool) string { return m.screen.View(focused) }

func (m *Model) Link() (start, end buffer.Pos, ok bool) { return m.screen.Link() }

func (m *Model) Language() string { return m.screen.Language() }

func (m *Model) Highlight() tea.Cmd { return m.screen.Highlight() }

func (m *Model) SetDiagnostics(items []diag.Diag) { m.screen.SetDiagnostics(items) }

func (m *Model) SetGitLines(lines map[int]git.LineChange) { m.screen.SetGitLines(lines) }

func (m *Model) HighlightMatches(query string) { m.screen.HighlightMatches(query) }

func (m *Model) ShowSuggestion(text string) { m.screen.ShowSuggestion(text) }

func (m *Model) ProblemPosition(severity diag.Severity) (index, total int) {
	return m.screen.ProblemPosition(severity)
}

func (m *Model) NextDiagnostic() { m.screen.NextDiagnostic() }

func (m *Model) NextOf(severity diag.Severity) { m.screen.NextOf(severity) }
