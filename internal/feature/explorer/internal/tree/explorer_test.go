package tree_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"

	"tie/config"
	"tie/internal/core/files"
	"tie/internal/feature/explorer/internal/tree"
)

const (
	treeWidth      = 30
	treeHeight     = 14
	treeTop        = 0
	projectHeaderY = -1
	firstFile      = "a.txt"
	secondFile     = "b.txt"
	moveToTrash    = "Move to Trash"
)

func key(t tea.KeyType, r ...rune) tea.KeyMsg { return tea.KeyMsg{Type: t, Runes: r} }

func mouseAt(x, y int, action tea.MouseAction, button tea.MouseButton) tea.MouseMsg {
	return tea.MouseMsg{X: x, Y: y, Action: action, Button: button}
}

func treeY(row int) int { return treeTop + row }

func exists(path string) bool {
	_, err := os.Stat(path)

	return err == nil
}

func newExplorer(t *testing.T, dir string) *tree.Model {
	t.Helper()
	m := tree.New(dir, config.Default())
	m.SetSize(treeWidth, treeHeight)

	return m
}

func useTrueColor(t *testing.T) {
	before := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(before) })
}

func screenLines(m *tree.Model) []string {
	lines := strings.Split(ansi.Strip(m.View(true)), "\n")

	for len(lines) < treeHeight {
		lines = append(lines, "")
	}

	return lines
}

func choose(t *testing.T, m *tree.Model, items []config.MenuItem, label, target string) {
	t.Helper()
	i := slices.IndexFunc(items, func(item config.MenuItem) bool { return item.Label == label })

	if i < 0 {
		t.Fatalf("no %q among %v", label, items)
	}

	m.Update(tree.Run{Action: items[i].Action, Target: target})
}

func TestDeleteAsksThenMovesToTrash(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, firstFile), []byte("hello foo\n"), 0o644)
	os.WriteFile(filepath.Join(dir, secondFile), []byte("bbb\n"), 0o644)
	m := newExplorer(t, dir)
	m.Update(key(tea.KeyDown))
	asked := m.Update(key(tea.KeyBackspace))

	if !exists(filepath.Join(dir, secondFile)) {
		t.Fatal("delete must ask first")
	}

	menu, isMenu := asked.(tree.Menu)

	if !isMenu {
		t.Fatalf("delete should ask with a menu, got %#v", asked)
	}

	choose(t, m, menu.Items, moveToTrash, menu.Target)

	if exists(filepath.Join(dir, secondFile)) || !exists(filepath.Join(files.TrashDir(), secondFile)) {
		t.Fatal("file should move to the trash")
	}
}

func TestRevealPutsTheCursorOnTheRevealedFile(t *testing.T) {
	m, dir := dragProject(t)
	guide := filepath.Join(dir, docsFolder, guideFile)
	m.Update(tree.Reveal{Path: guide})
	mustTreeRow(t, m, guideFile)
	opened := m.Update(key(tea.KeyEnter))

	if open, ok := opened.(tree.OpenFile); !ok || open.Path != guide {
		t.Fatalf("enter after a reveal should open the revealed guide.txt, got %#v", opened)
	}
}
