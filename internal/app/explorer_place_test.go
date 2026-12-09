package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/core/watch"
)

const (
	hiddenFileName  = ".hidden"
	toggleHiddenKey = "H"
	globalToggleKey = "ctrl+h"
	toggleHidden    = "toggleHidden"
	selectedRow     = 1
)

func TestDeleteConfirmOpensAtTheSidebarMiddleOnTheSelectedRow(t *testing.T) {
	m, _, _ := setup(t)
	m.Update(key(tea.KeyDown))
	m.Update(key(tea.KeyBackspace))

	if m.menu == nil {
		t.Fatal("delete should open its confirm menu")
	}

	wantX := max(0, min(m.sidebarWidth()/2, m.w-m.menu.Width()))
	wantY := max(0, min(treeY(selectedRow), m.h-1-m.menu.Height()))

	if m.menu.X != wantX || m.menu.Y != wantY {
		t.Fatalf("confirm menu at %d,%d, want %d,%d", m.menu.X, m.menu.Y, wantX, wantY)
	}
}

func hiddenShown(t *testing.T, m *Model, dir string) bool {
	t.Helper()
	os.WriteFile(filepath.Join(dir, hiddenFileName), nil, 0o644)
	m.Update(watch.ChangedMsg{})

	return treeRowOf(m, hiddenFileName) != missingTreeRow
}

func TestGlobalToggleHiddenBindingDoesNothing(t *testing.T) {
	m, dir, _ := setup(t)
	m.cfg.Keymap.Global[globalToggleKey] = toggleHidden
	m.Update(key(tea.KeyCtrlH))

	if m.cfg.Settings.ShowHiddenFiles || hiddenShown(t, m, dir) {
		t.Fatal("toggleHidden was never a global action; a global binding must not toggle hidden files")
	}
}

func TestTreeToggleHiddenBindingShowsHiddenFiles(t *testing.T) {
	m, dir, _ := setup(t)
	m.cfg.Keymap.Tree[toggleHiddenKey] = toggleHidden
	m.Update(key(tea.KeyRunes, []rune(toggleHiddenKey)...))

	if !m.cfg.Settings.ShowHiddenFiles || !hiddenShown(t, m, dir) {
		t.Fatal("a tree binding to toggleHidden should show hidden files")
	}
}

const (
	confirmShortcutKey = "y"
	confirmDeleteLabel = "Move to Trash"
	menuBorder         = "│"
)

func TestDeleteConfirmShowsNoShortcuts(t *testing.T) {
	m, _, _ := setup(t)
	m.cfg.Keymap.Tree[confirmShortcutKey] = "confirmDelete"
	m.Update(key(tea.KeyDown))
	m.Update(key(tea.KeyBackspace))

	for _, line := range screenLines(m) {
		_, afterLabel, found := strings.Cut(line, confirmDeleteLabel)

		if !found {
			continue
		}

		if shortcut, _, _ := strings.Cut(afterLabel, menuBorder); strings.TrimSpace(shortcut) != "" {
			t.Fatalf("the delete confirm should show no shortcuts, found %q in %q", shortcut, line)
		}

		return
	}

	t.Fatalf("no %q item on screen", confirmDeleteLabel)
}
