package app

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func clickMenuTitle(t *testing.T, m *Model, title string) {
	t.Helper()
	x := strings.Index(ansi.Strip(m.menuBarView()), title)
	if x < 0 {
		t.Fatalf("no %q in menu bar", title)
	}
	m.Update(click(x+1, 0))
}

func TestMenuBarShowsTitlesOnTopRow(t *testing.T) {
	m, _, _ := setup(t)
	top := ansi.Strip(strings.Split(m.View(), "\n")[0])
	for _, title := range []string{"File", "Edit", "View", "Go", "Help"} {
		if !strings.Contains(top, title) {
			t.Errorf("top row %q lacks %s", top, title)
		}
	}
}

func TestEditMenuSelectAll(t *testing.T) {
	m := openA(t)
	clickMenuTitle(t, m, "Edit")
	chooseMenuItem(t, m, m.cfg.Menus.MenuBar[1].Items, "Select All")
	if got := m.activeEditor().Buf.SelectedText(); got != "hello foo\n" {
		t.Fatalf("selected %q", got)
	}
}

func TestFileMenuNewFileAsksForName(t *testing.T) {
	m, _, _ := setup(t)
	clickMenuTitle(t, m, "File")
	chooseMenuItem(t, m, m.cfg.Menus.MenuBar[0].Items, "New File")
	if m.prompt == nil {
		t.Fatal("New File should prompt for a name")
	}
}

func TestClickingOpenTitleAgainClosesMenu(t *testing.T) {
	m, _, _ := setup(t)
	clickMenuTitle(t, m, "View")
	clickMenuTitle(t, m, "View")
	if m.menu != nil {
		t.Fatal("second click on the same title should close it")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
}
