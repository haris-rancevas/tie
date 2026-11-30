package menu

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"ide/config"
)

var items = []config.MenuItem{
	{Label: "New File", Action: "newFile"},
	{Label: "-"},
	{Label: "Rename", Action: "rename"},
	{Label: "Delete", Action: "delete"},
}

func key(k tea.KeyType) tea.KeyMsg { return tea.KeyMsg{Type: k} }

func mouse(x, y int, action tea.MouseAction, button tea.MouseButton) tea.MouseMsg {
	return tea.MouseMsg{X: x, Y: y, Action: action, Button: button}
}

func TestKeyboardSkipsSeparatorsAndChooses(t *testing.T) {
	m := New(items, nil, 10, 5)
	m.Key(key(tea.KeyDown))
	if chosen, done := m.Key(key(tea.KeyEnter)); !done || chosen != "rename" {
		t.Fatalf("chose %q done %v", chosen, done)
	}
}

func TestEscClosesWithoutChoice(t *testing.T) {
	m := New(items, nil, 0, 0)
	if chosen, done := m.Key(key(tea.KeyEsc)); !done || chosen != "" {
		t.Fatal("esc should close without a choice")
	}
}

func TestClickingAnItemChoosesIt(t *testing.T) {
	m := New(items, nil, 10, 5)
	x, y := m.ItemPosition(3)
	if chosen, done := m.Mouse(mouse(x, y, tea.MouseActionPress, tea.MouseButtonLeft)); !done || chosen != "delete" {
		t.Fatalf("chose %q", chosen)
	}
}

func TestHoverHighlightsAndOutsideClickCloses(t *testing.T) {
	m := New(items, nil, 10, 5)
	x, y := m.ItemPosition(2)
	m.Mouse(mouse(x, y, tea.MouseActionMotion, tea.MouseButtonNone))
	if m.cursor != 2 {
		t.Fatalf("hover cursor %d", m.cursor)
	}
	if chosen, done := m.Mouse(mouse(0, 0, tea.MouseActionPress, tea.MouseButtonLeft)); !done || chosen != "" {
		t.Fatal("clicking outside closes without a choice")
	}
	if _, done := m.Mouse(mouse(x, y-1, tea.MouseActionPress, tea.MouseButtonLeft)); done {
		t.Fatal("clicking a separator does nothing")
	}
}

func TestViewListsLabelsOnly(t *testing.T) {
	view := ansi.Strip(New(items, nil, 0, 0).View())
	if !strings.Contains(view, "New File") || !strings.Contains(view, "Delete") || strings.Contains(view, "newFile") {
		t.Fatalf("view:\n%s", view)
	}
}

func TestShortcutsAreRightAlignedAndDim(t *testing.T) {
	view := ansi.Strip(New(items, map[string]string{"newFile": "ctrl+n"}, 0, 0).View())
	row := strings.Split(view, "\n")[1]
	if !strings.Contains(row, "New File") || !strings.HasSuffix(strings.TrimRight(row, "│ "), "ctrl+n") {
		t.Fatalf("row %q", row)
	}
}
