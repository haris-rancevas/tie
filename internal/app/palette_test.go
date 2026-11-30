package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func typeInto(m *Model, text string) {
	for _, r := range text {
		m.Update(key(tea.KeyRunes, r))
	}
}

func TestPaletteOpensFiles(t *testing.T) {
	m, dir, _ := setup(t)
	m.Update(key(tea.KeyCtrlP))
	typeInto(m, "b.txt")
	m.Update(key(tea.KeyEnter))
	if m.palette != nil || m.activeEditor() == nil || m.activeEditor().Path != filepath.Join(dir, "b.txt") {
		t.Fatal("palette should open the chosen file and close")
	}
}

func TestPaletteRunsCommands(t *testing.T) {
	m := openA(t)
	m.Update(key(tea.KeyCtrlP))
	typeInto(m, ">select all")
	m.Update(key(tea.KeyEnter))
	if m.activeEditor().Buf.SelectedText() != "hello foo\n" {
		t.Fatal("command should run")
	}
}

func TestGoToLine(t *testing.T) {
	m, dir, _ := setup(t)
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("1\n2\n3\n"), 0o644)
	m.Update(key(tea.KeyEnter))
	m.Update(tea.WindowSizeMsg{Width: 140, Height: 20})
	m.runAction("goToLine")
	typeInto(m, "3")
	m.Update(key(tea.KeyEnter))
	if m.activeEditor().Buf.Cursor.Row != 2 {
		t.Fatalf("cursor %v", m.activeEditor().Buf.Cursor)
	}
}

func TestPaletteChangesSettings(t *testing.T) {
	m := openA(t)
	m.Update(key(tea.KeyCtrlP))
	typeInto(m, ">tab width: 8")
	m.Update(key(tea.KeyEnter))
	if m.cfg.Settings.TabWidth != 8 {
		t.Fatalf("tab width %d", m.cfg.Settings.TabWidth)
	}
}

func TestPaletteListsCommandsBeyondTheMenus(t *testing.T) {
	m := openTwoTabs(t)
	active := m.tabs.Active
	m.Update(key(tea.KeyCtrlP))
	typeInto(m, ">next tab")
	m.Update(key(tea.KeyEnter))
	if m.tabs.Active == active {
		t.Fatal("Next tab is not in any menu but should run from the palette")
	}
}

func TestRecentlyOpenedFileComesFirst(t *testing.T) {
	m, dir, _ := setup(t)
	m.Open(filepath.Join(dir, "a.txt"))
	m.Open(filepath.Join(dir, "b.txt"))
	m.Update(key(tea.KeyCtrlP))
	m.View()
	view := ansi.Strip(m.palette.View())
	if !strings.Contains(view, "recent") || strings.Index(view, "b.txt") > strings.Index(view, "a.txt") {
		t.Fatalf("the latest file should lead the list:\n%s", view)
	}
}
