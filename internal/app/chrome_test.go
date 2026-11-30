package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
)

func screenLines(m *Model) []string { return strings.Split(ansi.Strip(m.View()), "\n") }

func TestHeaderShowsBreadcrumbWithoutProjectName(t *testing.T) {
	m, dir, _ := setup(t)
	os.MkdirAll(filepath.Join(dir, "pkg", "util"), 0o755)
	path := filepath.Join(dir, "pkg", "util", "strings.go")
	os.WriteFile(path, []byte("package util\n"), 0o644)
	m.Open(path)
	top := screenLines(m)[0]
	if !strings.Contains(top, "pkg › util › strings.go") || strings.Contains(top, filepath.Base(dir)) {
		t.Fatalf("header %q", top)
	}
}

func TestHoveringAMenuTitleHighlightsIt(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(termenv.Ascii)
	m, _, _ := setup(t)
	before := m.menuBarView()
	m.Update(mouseAt(2, 0, tea.MouseActionMotion, tea.MouseButtonNone))
	if m.menuBarView() == before {
		t.Fatal("hovered title should be highlighted")
	}
}

func TestFooterSegmentsAreSeparated(t *testing.T) {
	m := openA(t)
	m.Update(tea.WindowSizeMsg{Width: 140, Height: 20})
	if line := statusLine(m); !strings.Contains(line, "a.txt • Ln 1, Col 1") {
		t.Fatalf("status %q", line)
	}
}

func TestSpinnerWhileLanguageServerStarts(t *testing.T) {
	m, dir, _ := setup(t)
	path := filepath.Join(dir, "x.go")
	os.WriteFile(path, []byte("package x\n"), 0o644)
	m.Open(path)
	m.Update(tea.WindowSizeMsg{Width: 140, Height: 20})
	m.lsp.servers["go"] = languageServer{status: serverStarting}
	first := statusLine(m)
	m.Update(m.spinner.Tick())
	if statusLine(m) == first || !strings.Contains(statusLine(m), "gopls") {
		t.Fatalf("spinner should animate: %q -> %q", first, statusLine(m))
	}
}

func TestHeaderDiagonalsFadeFromAccentToSecondary(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(termenv.Ascii)
	m, _, _ := setup(t)
	header := m.menuBarView()
	first := header[:strings.Index(header, "╱")]
	last := header[:strings.LastIndex(header, "╱")]
	if colorBefore(first) == colorBefore(last) {
		t.Fatal("diagonals should be a gradient, not one color")
	}
}

func colorBefore(s string) string {
	code := s[strings.LastIndex(s, "38;2;"):]
	return code[:strings.Index(code, "m")]
}
