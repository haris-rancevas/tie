package testkit

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"tie/internal/app/internal/routing"
	"tie/internal/app/internal/window"
	"tie/internal/ui/icons"
)

func ScreenLines(m *routing.Model) []string { return strings.Split(ScreenText(m), "\n") }

func StatusLine(m *routing.Model) string {
	lines := ScreenLines(m)

	return lines[len(lines)-1]
}

func ToastAt(m *routing.Model, text string) (row, col int) {
	for y, line := range ScreenLines(m) {
		if i := strings.Index(line, text); i >= 0 {
			return y, ansi.StringWidth(line[:i])
		}
	}

	return -1, -1
}

func ScreenText(m *routing.Model) string { return ansi.Strip(m.View()) }

func LinkCell(t *testing.T, m *routing.Model, text string) (int, int) {
	t.Helper()

	for y, line := range ScreenLines(m) {
		if x := strings.Index(line, text); x >= 0 && y > 0 {
			return ansi.StringWidth(line[:x]) + 1, y
		}
	}

	t.Fatalf("%q not on screen:\n%s", text, ScreenText(m))

	return 0, 0
}

func TreeY(row int) int { return window.TreeTop + row }

func EditorY(row int) int { return window.EditorTop + row }

func TextCell(m *routing.Model, col, row int) (x, y int) {
	return m.EditorX() + m.Docs.Current().GutterWidth() + col, EditorY(row)
}

func TabCenter(t *testing.T, m *routing.Model, i int) int {
	t.Helper()
	row := ansi.Strip(m.Docs.Tabs.View())
	name := filepath.Base(m.Docs.Tabs.Documents()[i].Path)
	at := strings.Index(row, name)

	if at < 0 {
		t.Fatalf("missing tab %q in %q", name, row)
	}

	return m.EditorX() + ansi.StringWidth(row[:at]) + ansi.StringWidth(name)/2
}

func FirstCloseX(t *testing.T, m *routing.Model) int {
	t.Helper()
	row := ansi.Strip(m.Docs.Tabs.View())
	at := strings.Index(row, " "+icons.UI().TabClose+" ")
	if hover := strings.Index(row, " "+icons.UI().Close+" "); hover >= 0 && (at < 0 || hover < at) {
		at = hover
	}

	if at < 0 {
		t.Fatalf("no close mark in %q", row)
	}

	return m.EditorX() + ansi.StringWidth(row[:at]) + 1
}
