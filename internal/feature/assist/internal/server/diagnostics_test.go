package server

import (
	"testing"

	"tie/config"
	"tie/internal/core/diag"
	"tie/internal/core/lsp"
	"tie/internal/feature/editor"
)

func TestSymbolsBecomeScopesOfTheirOwnFileOnly(t *testing.T) {
	mine := editor.New("/p/a.go", "x\n", config.Default().ResolvedSettings(), nil)
	other := editor.New("/p/b.go", "x\n", config.Default().ResolvedSettings(), nil)
	symbols := []lsp.Symbol{{Name: "main", Kind: "function", Span: lsp.Range{Start: lsp.Position{Line: 0}, End: lsp.Position{Line: 9}}}}
	newSession(".").Update(SymbolsMsg{"/p/a.go", symbols}, []*editor.Model{mine, other})

	if mine.SymbolAtCursor() != "main" || other.SymbolAtCursor() != "" {
		t.Fatalf("symbol in a.go %q, b.go %q", mine.SymbolAtCursor(), other.SymbolAtCursor())
	}
}

func TestProblemsAreCountedPerFileTheServerReported(t *testing.T) {
	s := newSession(".")
	items := []lsp.Diagnostic{{Severity: 1}, {Severity: 1}, {Severity: 2}, {Severity: 4}}
	s.Update(DiagnosticsMsg{d: lsp.Diagnostics{Path: "/p/a.ts", Items: items}}, nil)
	s.Update(DiagnosticsMsg{d: lsp.Diagnostics{Path: "/p/clean.ts"}}, nil)
	problems := s.Problems()

	if problems["/p/a.ts"] != (diag.ProblemCount{Errors: 2, Warnings: 1}) {
		t.Fatalf("a.ts %+v", problems["/p/a.ts"])
	}

	if _, listed := problems["/p/clean.ts"]; listed {
		t.Fatal("a file without problems is not listed")
	}
}

func TestClosedFilesKeepTheirLastProblems(t *testing.T) {
	s := newSession(".")
	open := editor.New("/p/a.ts", "x\n", config.Default().ResolvedSettings(), nil)
	report := func(items []lsp.Diagnostic, editors ...*editor.Model) {
		s.Update(DiagnosticsMsg{d: lsp.Diagnostics{Path: "/p/a.ts", Items: items}}, editors)
	}

	report([]lsp.Diagnostic{{Severity: 1}}, open)
	s.Forget(open)
	report(nil)

	if s.Problems()["/p/a.ts"].Errors != 1 {
		t.Fatal("the server clearing a closed file should not wipe what was found")
	}

	report([]lsp.Diagnostic{{Severity: 1}})
	report(nil)

	if _, listed := s.Problems()["/p/a.ts"]; listed {
		t.Fatal("a later clear of a file that is not open should drop its problems")
	}

	report(nil, open)

	if _, listed := s.Problems()["/p/a.ts"]; listed {
		t.Fatal("an open file that the server clears has no problems")
	}
}

func TestClosingWithoutSavingDropsTheUnsavedProblems(t *testing.T) {
	s := newSession(".")
	e := editor.New("/p/a.ts", "x\n", config.Default().ResolvedSettings(), nil)
	e.Buf.Insert("nonsense")
	s.Update(DiagnosticsMsg{d: lsp.Diagnostics{Path: "/p/a.ts", Items: []lsp.Diagnostic{{Severity: 1}}}}, []*editor.Model{e})
	s.Forget(e)

	if _, listed := s.Problems()["/p/a.ts"]; listed {
		t.Fatal("problems found in discarded edits should not outlive the tab")
	}
}
