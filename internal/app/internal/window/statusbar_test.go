package window_test

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"

	"tie/internal/app/internal/routing"
	"tie/internal/app/internal/testkit"
	"tie/internal/core/diag"
	"tie/internal/ui/icons"
)

func clickStatus(t *testing.T, m *routing.Model, text string) {
	t.Helper()
	line := testkit.StatusLine(m)
	x := strings.Index(line, text)

	if x < 0 {
		t.Fatalf("status bar %q lacks %q", line, text)
	}

	m.Update(testkit.MouseAt(ansi.StringWidth(line[:x])+1, m.H-1, tea.MouseActionPress, tea.MouseButtonLeft))
}

func TestClickingLineEndingConvertsToCRLF(t *testing.T) {
	m := testkit.OpenA(t)
	m.Cfg.Settings.StatusBar.Right = append(m.Cfg.Settings.StatusBar.Right, "lineEnding")
	m.Update(tea.WindowSizeMsg{Width: 140, Height: 20})
	clickStatus(t, m, " LF ")

	if got := m.Docs.Current().Buf.String(); got != "hello foo\r\n" {
		t.Fatalf("buffer %q", got)
	}

	if !strings.Contains(testkit.StatusLine(m), "CRLF") || !m.Docs.Current().Buf.Dirty {
		t.Fatal("status should show CRLF and the file is unsaved")
	}

	m.Update(testkit.Key(tea.KeyCtrlZ))

	if m.Docs.Current().Buf.String() != "hello foo\n" {
		t.Fatal("line ending change should be undoable")
	}
}

func TestClickingDiagnosticCountJumpsToNextProblem(t *testing.T) {
	m := testkit.OpenA(t)
	m.Update(tea.WindowSizeMsg{Width: 140, Height: 20})
	m.Docs.Current().SetDiagnostics([]diag.Diag{{Row: 0, Start: 6, End: 9, Severity: diag.SevError, Message: "bad foo"}})
	clickStatus(t, m, icons.Label(icons.UI().Errors, "1"))

	if m.Docs.Current().Buf.Cursor.Col != 6 {
		t.Fatalf("cursor %v", m.Docs.Current().Buf.Cursor)
	}
}

func TestClickingTheWarningCountJumpsToTheNextWarning(t *testing.T) {
	m := testkit.OpenA(t)
	m.Update(tea.WindowSizeMsg{Width: 140, Height: 20})
	m.Docs.Current().SetDiagnostics([]diag.Diag{
		{Row: 0, Start: 1, End: 2, Severity: diag.SevError, Message: "bad"},
		{Row: 0, Start: 6, End: 9, Severity: diag.SevWarning, Message: "meh"},
	})

	clickStatus(t, m, icons.Label(icons.UI().Warnings, "1"))

	if m.Docs.Current().Buf.Cursor.Col != 6 {
		t.Fatalf("cursor %v", m.Docs.Current().Buf.Cursor)
	}
}

func TestStatusBarLayoutComesFromSettings(t *testing.T) {
	m := testkit.OpenA(t)
	m.Update(tea.WindowSizeMsg{Width: 140, Height: 20})
	m.Cfg.Settings.StatusBar.Right = []string{"encoding"}
	line := testkit.StatusLine(m)

	if !strings.Contains(line, "UTF-8") || strings.Contains(line, "plaintext") {
		t.Fatalf("status bar %q", line)
	}
}

func TestClickingTheFilePathCopiesItAndHoverUnderlinesIt(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(termenv.Ascii)
	m, _, clip := testkit.Setup(t)
	m.Update(testkit.Key(tea.KeyEnter))
	m.Update(tea.WindowSizeMsg{Width: 140, Height: 20})
	line := testkit.StatusLine(m)
	at := strings.Index(line, "a.txt")

	if at < 0 {
		t.Fatalf("no file name in %q", line)
	}

	x := ansi.StringWidth(line[:at])
	m.Update(testkit.MouseAt(x, m.H-1, tea.MouseActionMotion, tea.MouseButtonNone))

	if footer := strings.Split(m.View(), "\n")[m.H-1]; !strings.Contains(footer, "\x1b[4") && !strings.Contains(footer, "\x1b[1;4") || !strings.Contains(footer, icons.UI().Copy) {
		t.Fatalf("hovering the path should underline it and show the copy icon: %q", footer)
	}

	m.Update(testkit.MouseAt(x, m.H-1, tea.MouseActionPress, tea.MouseButtonLeft))

	if clip.Text != "a.txt" {
		t.Fatalf("clipboard %q", clip.Text)
	}

	toast, col := testkit.ToastAt(m, "Copied relative path")

	if toast != m.H-1-2 || col < x-6 || col > x {
		t.Fatalf("toast should sit right above the path (row %d, col ~%d), found row %d col %d:\n%s", m.H-3, x, toast, col, ansi.Strip(m.View()))
	}
}
