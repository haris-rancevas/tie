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


func TestActiveTabHasAnAccentBarBelowIt(t *testing.T) {
	m := openTwoTabs(t)
	lines := screenLines(m)
	names, bar := lines[tabBarY], lines[tabBarY+1]
	barRunes := []rune(bar)
	activeCol := len([]rune(names[:strings.Index(names, "b.txt")]))
	if barRunes[activeCol] != '━' || barRunes[activeCol+4] != '━' {
		t.Fatalf("accent bar missing under the active tab:\n%s\n%s", names, bar)
	}
	inactiveCol := len([]rune(names[:strings.Index(names, "a.txt ×")]))
	if barRunes[inactiveCol] == '━' {
		t.Fatal("inactive tabs have no accent bar")
	}
}

func TestPanesAreSeparatedBySpaceNotALine(t *testing.T) {
	m := openA(t)
	for _, line := range screenLines(m)[editorY(0) : m.h-2] {
		if strings.Contains(line, "│") {
			t.Fatalf("divider line found: %q", line)
		}
	}
}

func TestSidebarStartsWithAFilesLabel(t *testing.T) {
	m, _, _ := setup(t)
	label := screenLines(m)[bodyTop]
	if !strings.HasPrefix(label, "  Files ─") {
		t.Fatalf("label row %q", label)
	}
}

func TestHeaderIsJustTheMenuWords(t *testing.T) {
	m := openA(t)
	if top := strings.TrimSpace(screenLines(m)[0]); top != "File  Edit  View  Go  Help" {
		t.Fatalf("header %q", top)
	}
}

func TestFooterIsQuietText(t *testing.T) {
	m := openA(t)
	m.Update(tea.WindowSizeMsg{Width: 140, Height: 20})
	line := statusLine(m)
	if !strings.Contains(line, "a.txt  Ln 1, Col 1") {
		t.Fatalf("status %q", line)
	}
	for _, clutter := range []string{"•", "⚙", "UTF-8", "Palette"} {
		if strings.Contains(line, clutter) {
			t.Errorf("footer still shows %q", clutter)
		}
	}
}

func TestBarsHaveABlankRowBetweenThemAndTheBody(t *testing.T) {
	m := openA(t)
	lines := screenLines(m)
	for _, row := range []int{menuBarHeight, m.h - 2} {
		if strings.TrimSpace(lines[row]) != "" {
			t.Errorf("row %d should be blank: %q", row, lines[row])
		}
	}
}
