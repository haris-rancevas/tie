package diagnostics

import (
	"testing"

	"tie/internal/core/buffer"
	"tie/internal/core/diag"
	"tie/internal/core/lsp"
)

func TestUnusedCodeCountsAsAWarningButOtherHintsDoNot(t *testing.T) {

	items := []lsp.Diagnostic{{Severity: 4, Tags: []int{lsp.TagUnnecessary}}, {Severity: 4}, {Severity: 3, Tags: []int{lsp.TagUnnecessary}}}

	if got := Count(items); got != (diag.ProblemCount{Warnings: 2}) {
		t.Fatalf("problems %+v", got)
	}
}

func TestDiagnosticColumnsFollowUTF16AfterEmoji(t *testing.T) {
	b := buffer.New("😀abc")
	items := []lsp.Diagnostic{{Range: lsp.Range{Start: lsp.Position{Character: 2}, End: lsp.Position{Character: 5}}}}
	got := ForBuffer(b, items)
	if len(got) != 1 || got[0].Start != 1 || got[0].End != 4 {
		t.Fatalf("expected abc to be marked, got %+v", got)
	}
}
