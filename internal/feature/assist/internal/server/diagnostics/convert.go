package diagnostics

import (
	"tie/internal/core/buffer"
	"tie/internal/core/diag"
	"tie/internal/core/lsp"
)

func severityOf(d lsp.Diagnostic) diag.Severity {
	severity := diag.Severity(max(d.Severity, int(diag.SevError)))

	if d.Unnecessary() && severity > diag.SevWarning {
		return diag.SevWarning
	}

	return severity
}

func Count(items []lsp.Diagnostic) diag.ProblemCount {
	var count diag.ProblemCount
	for _, item := range items {
		count.Add(severityOf(item))
	}

	return count
}

func ForBuffer(b *buffer.Buffer, items []lsp.Diagnostic) []diag.Diag {
	itemsForFile := make([]diag.Diag, 0, len(items))

	for _, d := range items {
		if d.Range.Start.Line < len(b.Lines) {
			itemsForFile = append(itemsForFile, toEditorDiag(b, d))
		}
	}

	return itemsForFile
}

func toEditorDiag(b *buffer.Buffer, d lsp.Diagnostic) diag.Diag {
	row := d.Range.Start.Line

	return diag.Diag{
		Row:      row,
		Start:    b.RuneCol(row, d.Range.Start.Character),
		End:      b.RuneCol(row, d.Range.EndCharacterOnStartLine()),
		Severity: severityOf(d),
		Message:  d.Message,
	}
}
