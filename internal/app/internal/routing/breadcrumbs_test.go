package routing_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"tie/internal/app/internal/routing"
	"tie/internal/app/internal/testkit"
	"tie/internal/app/internal/window"
)

// clickCrumb clicks the last crumb text before the file name, a folder or a separator.
func clickCrumb(t *testing.T, m *routing.Model, text string) {
	t.Helper()
	row := testkit.ScreenLines(m)[window.BodyTop]
	i := strings.LastIndex(row, text)

	if i <= strings.Index(row, "│") {
		t.Fatalf("no crumb %q in %q", text, row)
	}

	m.Update(testkit.Click(ansi.StringWidth(row[:i]), window.BodyTop))
}

func clickMenuRow(t *testing.T, m *routing.Model, label string) {
	t.Helper()

	for y, line := range strings.Split(ansi.Strip(m.Menu.View()), "\n") {
		if strings.Contains(line, label) {
			m.Update(testkit.Click(m.Menu.X+3, m.Menu.Y+y))

			return
		}
	}

	t.Fatalf("no %q in menu:\n%s", label, ansi.Strip(m.Menu.View()))
}

func TestBreadcrumbFoldersRevealAndSeparatorsBrowse(t *testing.T) {
	m, dir, _ := testkit.Setup(t)
	os.Mkdir(filepath.Join(dir, "docs"), 0o755)
	os.WriteFile(filepath.Join(dir, "docs", "guide.md"), []byte("# guide\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "docs", "notes.txt"), []byte("notes\n"), 0o644)
	testkit.Deliver(m, m.Session.OpenFile(filepath.Join(dir, "docs", "guide.md"), false))

	if row := testkit.ScreenLines(m)[window.BodyTop]; !strings.Contains(row, filepath.Base(dir)+" › docs › guide.md") {
		t.Fatalf("crumbs row %q", row)
	}

	clickCrumb(t, m, "docs")

	if m.Menu != nil || m.Focus != window.FocusTree {
		t.Fatal("a folder crumb should reveal the folder in the explorer")
	}

	clickCrumb(t, m, "›")
	menu := ansi.Strip(m.Menu.View())

	if !strings.Contains(menu, "Back to "+filepath.Base(dir)) || !strings.Contains(menu, "notes.txt") {
		t.Fatalf("docs menu:\n%s", menu)
	}

	clickMenuRow(t, m, "Back to")
	clickMenuRow(t, m, "a.txt")

	if m.Menu != nil || m.Docs.Current().Path != filepath.Join(dir, "a.txt") {
		t.Fatalf("a.txt should open, menu %v", m.Menu != nil)
	}
}
