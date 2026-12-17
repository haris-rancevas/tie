package server

import (
	"slices"

	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/core/diag"
	"tie/internal/feature/assist/internal/server/diagnostics"
	"tie/internal/feature/editor"
)

func (s *Session) gotDiagnostics(msg DiagnosticsMsg, editors []*editor.Model) tea.Cmd {
	switch {
	case len(msg.d.Items) > 0 || isOpen(editors, msg.d.Path):
		s.diags[msg.d.Path] = msg.d.Items
	case !s.closed[msg.d.Path]:
		delete(s.diags, msg.d.Path)
	}

	delete(s.closed, msg.d.Path)

	cmds := []tea.Cmd{listen(msg.client)}

	for _, e := range editors {
		if e.Path == msg.d.Path {
			e.SetDiagnostics(diagnostics.ForBuffer(e.Buf, msg.d.Items))
			cmds = append(cmds, s.Symbols(e))
		}
	}

	return tea.Batch(cmds...)
}

func isOpen(editors []*editor.Model, path string) bool {
	return slices.ContainsFunc(editors, func(e *editor.Model) bool { return e.Path == path })
}

func (s *Session) Problems() map[string]diag.ProblemCount {
	problems := map[string]diag.ProblemCount{}
	for path, items := range s.diags {
		if count := diagnostics.Count(items); count.Worst() != 0 {
			problems[path] = count
		}
	}

	return problems
}
