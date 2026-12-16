package rendering

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"tie/internal/core/buffer"
	"tie/internal/core/diag"
	"tie/internal/feature/editor/internal/viewport"
	"tie/internal/ui"
	"tie/internal/ui/icons"
	"tie/internal/ui/theme"
)

const (
	ruleWidth      = 3
	maxMarkedCount = 9
	markerOverflow = "9+"
)

func (m *Renderer) rule() string { return m.ruleFor("") }

func (m *Renderer) ruleFor(change string) string {
	return " " + lipgloss.NewStyle().Foreground(theme.GitRule(change)).Render(icons.UI().GutterRule) + " "
}

func (m *Renderer) emptyRow() string {
	return theme.Gutter.Render(fmt.Sprintf("%*s", m.GutterWidth()-ruleWidth, "~")) + m.rule()
}

func (m *Renderer) gutter(vr viewport.Row) string {
	if vr.Continued {
		return strings.Repeat(" ", m.GutterWidth()-ruleWidth) + m.rule()
	}

	number := theme.Gutter

	if vr.Line == m.Buf.Cursor.Row {
		number = theme.GutterActive
	}

	return m.marker(vr.Line) + " " + number.Render(fmt.Sprintf("%*d", m.LineDigits(), vr.Line+1)) + m.ruleFor(m.gitLines[vr.Line].String())
}

func (m *Renderer) ProblemCount() diag.ProblemCount {
	var count diag.ProblemCount

	for _, d := range m.diags {
		count.Add(d.Severity)
	}

	return count
}

func (m *Renderer) marker(row int) string {
	d, ok := m.DiagAt(row)

	if !ok {
		return strings.Repeat(" ", viewport.MarkerWidth)
	}

	mark := ui.SeverityStyle(d.Severity).Render(icons.UI().Problem)

	if count := m.problemsOnRow(row); count > 0 {
		mark = ui.Count(ui.SeverityGlyph(d.Severity), countLabel(count), ui.SeverityColor(d.Severity), lipgloss.NewStyle())
	}

	return strings.Repeat(" ", max(0, viewport.MarkerWidth-lipgloss.Width(mark))) + mark
}

func countLabel(count int) string {
	if count > maxMarkedCount {
		return markerOverflow
	}

	return fmt.Sprint(count)
}

func (m *Renderer) problemsOnRow(row int) int {
	count := 0

	for _, d := range m.diags {
		if d.Row == row && d.Severity.IsProblem() {
			count++
		}
	}

	return count
}

func (m *Renderer) DiagAt(row int) (diag.Diag, bool) {
	var best diag.Diag

	for _, d := range m.diags {
		if d.Row == row && (best.Severity == 0 || d.Severity < best.Severity) {
			best = d
		}
	}

	return best, best.Severity != 0
}

func (m *Renderer) ProblemsAt(p buffer.Pos) []diag.Diag {
	var found []diag.Diag

	for _, d := range m.diags {
		if d.Row == p.Row && p.Col >= d.Start && p.Col < max(d.End, d.Start+1) {
			found = append(found, d)
		}
	}

	return found
}

func (m *Renderer) diagMask(row int) map[int]diag.Severity {
	mask := map[int]diag.Severity{}

	for _, d := range m.diags {
		if d.Row != row {
			continue
		}

		for c := d.Start; c < max(d.End, d.Start+1); c++ {
			if cur, ok := mask[c]; !ok || d.Severity < cur {
				mask[c] = d.Severity
			}
		}
	}

	return mask
}
