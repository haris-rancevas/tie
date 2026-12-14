package assist

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"tie/config"
	"tie/internal/core/buffer"
	"tie/internal/core/diag"
	"tie/internal/feature/editor"
)

func TestHoveringAProblemShowsItsMessageEvenWithoutDocs(t *testing.T) {
	s, e := New(".", config.Default(), nil), editor.New("a.go", "package process", config.Default().ResolvedSettings(), nil)
	e.SetDiagnostics([]diag.Diag{{Row: 0, Start: 8, End: 9, Severity: diag.SevError, Message: "Cannot find name 'process'."}})
	s.HoverAt(e, buffer.Pos{Row: 0, Col: 8}, 0, 0, 0)
	s.Update(HoverMsg{requestID: s.hover.requestID}, nil, e)

	if !strings.Contains(ansi.Strip(s.hover.popup), "Cannot find name 'process'.") {
		t.Fatalf("popup %q", ansi.Strip(s.hover.popup))
	}

	s.HoverAt(e, buffer.Pos{Row: 0, Col: 2}, 0, 0, 0)
	s.Update(HoverMsg{requestID: s.hover.requestID}, nil, e)

	if s.hasPopup() {
		t.Fatal("no problem and no docs under the mouse, no popup")
	}
}
