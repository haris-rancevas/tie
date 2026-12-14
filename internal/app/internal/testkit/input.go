package testkit

import (
	"slices"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"tie/config"
	"tie/internal/app/internal/routing"
)

func RightClick(m *routing.Model, x, y int) {
	m.Update(MouseAt(x, y, tea.MouseActionPress, tea.MouseButtonRight))
}

func ChooseMenuItem(t *testing.T, m *routing.Model, items []config.MenuItem, label string) {
	t.Helper()

	if m.Menu == nil {
		t.Fatal("no menu open")
	}

	i := slices.IndexFunc(items, func(item config.MenuItem) bool { return item.Label == label })
	x, y := m.Menu.ItemPosition(i)
	m.Update(MouseAt(x, y, tea.MouseActionPress, tea.MouseButtonLeft))
}

func ClickText(t *testing.T, m *routing.Model, text string) tea.Cmd {
	t.Helper()

	for y, line := range ScreenLines(m) {
		if i := strings.Index(line, text); i >= 0 {
			_, cmd := m.Update(MouseAt(ansi.StringWidth(line[:i]), y, tea.MouseActionPress, tea.MouseButtonLeft))

			return cmd
		}
	}

	t.Fatalf("%q is not on screen:\n%s", text, ansi.Strip(m.View()))

	return nil
}

func TypeInto(m *routing.Model, text string) {
	for _, r := range text {
		m.Update(Key(tea.KeyRunes, r))
	}
}

func Key(t tea.KeyType, r ...rune) tea.KeyMsg { return tea.KeyMsg{Type: t, Runes: r} }

func Click(x, y int) tea.MouseMsg {
	return tea.MouseMsg{X: x, Y: y, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft}
}

func ClickTree(m *routing.Model, row int) {
	m.Update(Click(3, TreeY(row)))
	m.Update(MouseAt(3, TreeY(row), tea.MouseActionRelease, tea.MouseButtonNone))
}

func KeepFromTree(m *routing.Model, row int) {
	ClickTree(m, row)
	ClickTree(m, row)
}

func MouseAt(x, y int, action tea.MouseAction, button tea.MouseButton) tea.MouseMsg {
	return tea.MouseMsg{X: x, Y: y, Action: action, Button: button}
}
