package window_test

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"tie/internal/app/internal/routing"
	"tie/internal/app/internal/testkit"
	"tie/internal/ui/icons"
)

func clickMenuTitle(t *testing.T, m *routing.Model, title string) {
	t.Helper()
	x := strings.Index(ansi.Strip(m.MenuBarView()), title)

	if x < 0 {
		t.Fatalf("no %q in menu bar", title)
	}

	m.Update(testkit.Click(x+1, 0))
}

func TestMenuBarShowsTitlesOnTopRow(t *testing.T) {
	m, _, _ := testkit.Setup(t)
	top := ansi.Strip(strings.Split(m.View(), "\n")[0])

	for _, title := range []string{"File", "Edit", "View", "Go"} {
		if !strings.Contains(top, title) {
			t.Errorf("top row %q lacks %s", top, title)
		}
	}
}

func TestEditMenuSelectAll(t *testing.T) {
	m := testkit.OpenA(t)
	clickMenuTitle(t, m, "Edit")
	testkit.ChooseMenuItem(t, m, m.Cfg.Menus.MenuBar[1].Items, "Select All")

	if got := m.Docs.Current().Buf.SelectedText(); got != "hello foo\n" {
		t.Fatalf("selected %q", got)
	}
}

func TestFileMenuNewFileAsksForName(t *testing.T) {
	m, _, _ := testkit.Setup(t)
	clickMenuTitle(t, m, "File")
	testkit.ChooseMenuItem(t, m, m.Cfg.Menus.MenuBar[0].Items, "New File")

	if !m.Tree.Editing() {
		t.Fatal("New File should ask for a name in the tree")
	}
}

func TestClickingOpenTitleAgainClosesMenu(t *testing.T) {
	m, _, _ := testkit.Setup(t)
	clickMenuTitle(t, m, "View")
	clickMenuTitle(t, m, "View")

	if m.Menu != nil {
		t.Fatal("second click on the same title should close it")
	}

	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
}

func TestToggleItemShowsACheckAndKeepsTheMenuOpen(t *testing.T) {
	m, _, _ := testkit.Setup(t)
	before := m.Cfg.Settings.ShowHiddenFiles
	clickMenuTitle(t, m, "View")
	hasCheck := func() bool { return strings.Contains(ansi.Strip(m.Menu.View()), icons.UI().CheckboxOn) }

	if hasCheck() != before {
		t.Fatal("the check should mirror the current setting")
	}

	testkit.ChooseMenuItem(t, m, m.Cfg.Menus.MenuBar[2].Items, "Hidden Files")

	if m.Menu == nil || m.Cfg.Settings.ShowHiddenFiles == before || hasCheck() == before {
		t.Fatal("toggling should flip the setting and its check while the menu stays open")
	}
}
