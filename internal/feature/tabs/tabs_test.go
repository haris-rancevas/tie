package tabs

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"tie/config"
	"tie/internal/core/diag"
	"tie/internal/feature/editor"
	"tie/internal/ui/icons"
)

const barWidth = 40

func barWithTabs(count int) *Model {
	b := New(config.Default(), func() string { return "" })

	for i := range count {
		b.Add(editor.New(fmt.Sprintf("file%02d.go", i), "", config.Default().ResolvedSettings(), nil))
	}

	return b
}

func wheel(button tea.MouseButton) tea.MouseMsg {
	return tea.MouseMsg{Button: button, Action: tea.MouseActionPress}
}

func TestActiveTabIsKeptInView(t *testing.T) {
	b := barWithTabs(10)

	if view := ansi.Strip(b.render(barWidth)); !strings.Contains(view, "file09.go") {
		t.Fatalf("the newest, active tab should be visible: %q", view)
	}
}

func TestWheelScrollsByColumnsNotWholeTabs(t *testing.T) {
	b := barWithTabs(10)
	before := ansi.Strip(b.render(barWidth))
	b.mouse(wheel(tea.MouseButtonWheelUp), 0)
	after := ansi.Strip(b.render(barWidth))

	if shift := strings.Index(after, "file08.go") - strings.Index(before, "file08.go"); shift != scrollColumns {
		t.Fatalf("one wheel step should shift %d columns, shifted %d:\n%q\n%q", scrollColumns, shift, before, after)
	}

	b.mouse(wheel(tea.MouseButtonWheelRight), 0)

	if ansi.Strip(b.render(barWidth)) != before {
		t.Fatal("horizontal wheel should scroll back")
	}
}

func TestScrollStopsAtTheEdges(t *testing.T) {
	b := barWithTabs(10)

	for range 200 {
		b.mouse(wheel(tea.MouseButtonWheelUp), 0)
	}

	if view := ansi.Strip(b.render(barWidth)); !strings.Contains(view, "file00.go") || len([]rune(view)) != barWidth {
		t.Fatalf("scrolling far left should stop at the first tab: %q", view)
	}
}

func newEditor(name string) *editor.Model {
	return editor.New(name, "", config.Default().ResolvedSettings(), nil)
}

func TestPreviewTabIsReplacedUntilPinned(t *testing.T) {
	b := barWithTabs(1)
	first := newEditor("a.go")

	if replaced := b.AddPreview(first); replaced != nil || !b.IsPreview(b.active) {
		t.Fatal("the first preview opens a new tab")
	}

	if replaced := b.AddPreview(newEditor("b.go")); replaced != first || len(b.editors) != 2 {
		t.Fatalf("the next preview replaces it, %d tabs", len(b.editors))
	}

	b.pin(b.active)
	b.AddPreview(newEditor("c.go"))

	if len(b.editors) != 3 {
		t.Fatal("after pinning, a new preview gets its own tab")
	}
}

func TestPreviewIndexFollowsClosedTabs(t *testing.T) {
	b := barWithTabs(2)
	b.AddPreview(newEditor("p.go"))
	b.Remove(0)

	if !b.IsPreview(1) || filepath.Base(b.editors[1].Path) != "p.go" {
		t.Fatal("closing a tab before the preview keeps the preview marked")
	}

	b.Remove(1)

	if b.IsPreview(0) {
		t.Fatal("closing the preview clears it")
	}
}

func TestTabShowsErrorAndWarningCountsApart(t *testing.T) {
	b := barWithTabs(1)
	e := b.editors[0]
	warnings := []diag.Diag{{Severity: diag.SevWarning}, {Severity: diag.SevWarning}}
	e.SetDiagnostics(warnings)

	if label := ansi.Strip(b.label(0)); !strings.Contains(label, "file00.go "+icons.Label(icons.UI().Warnings, "2")) {
		t.Fatalf("warnings: %q", label)
	}

	e.SetDiagnostics(append(warnings, diag.Diag{Severity: diag.SevError}))

	if label := ansi.Strip(b.label(0)); !strings.Contains(label, icons.Label(icons.UI().Errors, "1")+" "+icons.Label(icons.UI().Warnings, "2")) {
		t.Fatalf("errors and warnings each show their own count: %q", label)
	}
}

func TestProblemBadgeKeepsClearOfTheNameMark(t *testing.T) {
	b := barWithTabs(1)
	e := b.editors[0]
	e.Buf.Insert("x")
	e.SetDiagnostics([]diag.Diag{{Severity: diag.SevError}})
	label := ansi.Strip(b.label(0))
	want := "file00.go" + "*" + " " + icons.Label(icons.UI().Errors, "1") + pillPadding

	if !strings.HasSuffix(label, want) {
		t.Fatalf("label %q, want %q", label, want)
	}
}

func TestOpeningAnotherPreviewPreservesEdits(t *testing.T) {
	b := barWithTabs(0)
	e := newEditor("first.txt")
	b.AddPreview(e)
	e.Buf.Insert("unsaved")
	b.AddPreview(newEditor("next.txt"))
	view := ansi.Strip(b.render(80))

	if !strings.Contains(view, "first.txt*") || !strings.Contains(view, "next.txt") {
		t.Fatalf("edited preview lost when opening another file: %q", view)
	}
}

func TestDocumentSnapshotSurvivesClosingATab(t *testing.T) {
	b := barWithTabs(2)
	before := b.Documents()
	b.Remove(0)

	if filepath.Base(before[0].Path) != "file00.go" || before[1] == nil {
		t.Fatal("closing a tab changed an earlier list of documents")
	}
}

func TestHoveringATabTurnsItsIconIntoACloseButton(t *testing.T) {
	b := barWithTabs(2)
	b.render(barWidth)
	closeX := b.spans[0].Start + closeAreaStart

	if strings.Contains(ansi.Strip(b.label(0)), icons.UI().TabClose) {
		t.Fatal("a tab shows its close button only while hovered")
	}

	b.mouse(tea.MouseMsg{Action: tea.MouseActionMotion}, closeX)

	if !strings.HasPrefix(ansi.Strip(b.label(0)), pillPadding+icons.UI().TabClose) {
		t.Fatalf("the hovered tab should show the close button where its icon was: %q", ansi.Strip(b.label(0)))
	}

	if click, i := b.mouse(tea.MouseMsg{Button: tea.MouseButtonLeft, Action: tea.MouseActionPress}, closeX); click != closeRequested || i != 0 {
		t.Fatalf("clicking the close button gave %v on tab %d", click, i)
	}

	if click, _ := b.mouse(tea.MouseMsg{Button: tea.MouseButtonLeft, Action: tea.MouseActionPress}, b.spans[0].Start+closeAreaEnd+1); click != selected {
		t.Fatal("clicking the name selects the tab")
	}
}

func TestALongNameIsShownInFull(t *testing.T) {
	b := New(config.Default(), func() string { return "" })
	b.Add(newEditor("a_rather_long_file_name.go"))

	if view := ansi.Strip(b.render(barWidth)); !strings.Contains(view, "a_rather_long_file_name.go") {
		t.Fatalf("the whole name should show: %q", view)
	}
}
