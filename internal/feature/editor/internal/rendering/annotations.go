package rendering

import (
	"cmp"
	"maps"
	"slices"

	"tie/internal/core/buffer"
	"tie/internal/core/diag"
	"tie/internal/core/git"
)

func (m *Renderer) SetDiagnostics(items []diag.Diag) {
	m.diags = append(m.diags[:0], items...)
}

func (m *Renderer) SetGitLines(lines map[int]git.LineChange) {
	m.gitLines = maps.Clone(lines)
	m.gitGeneration++
}

func (m *Renderer) HighlightMatches(query string) { m.query = query }

func (m *Renderer) ShowSuggestion(text string) { m.ghost = text }

func (m *Renderer) problems() []diag.Diag {
	diags := slices.DeleteFunc(slices.Clone(m.diags), func(d diag.Diag) bool { return !d.Severity.IsProblem() })
	slices.SortFunc(diags, func(a, b diag.Diag) int { return cmp.Or(cmp.Compare(a.Row, b.Row), cmp.Compare(a.Start, b.Start)) })

	return diags
}

func (m *Renderer) ProblemPosition(severity diag.Severity) (index, total int) {
	for _, d := range m.problems() {
		if d.Severity != severity {
			continue
		}

		total++

		if index == 0 && slices.Contains(m.ProblemsAt(m.Buf.Cursor), d) {
			index = total
		}
	}

	return index, total
}

func (m *Renderer) NextDiagnostic() { m.nextIn(m.problems()) }

func (m *Renderer) NextOf(severity diag.Severity) {
	m.nextIn(slices.DeleteFunc(m.problems(), func(d diag.Diag) bool { return d.Severity != severity }))
}

func (m *Renderer) nextIn(diags []diag.Diag) {
	for _, d := range diags {
		if p := (buffer.Pos{Row: d.Row, Col: d.Start}); m.Buf.Cursor.Less(p) {
			m.GoTo(p)

			return
		}
	}

	if len(diags) > 0 {
		m.GoTo(buffer.Pos{Row: diags[0].Row, Col: diags[0].Start})
	}
}
