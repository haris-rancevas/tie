package suggestions

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"tie/config"
	"tie/internal/core/buffer"
	"tie/internal/feature/editor"
)

func TestTheListOpensOnWordsAndDotsButNotNumbersOrSpaces(t *testing.T) {
	e := editor.New("a.ts", "xs.\nco\n12\n", config.Default().Settings, nil)
	typed := func(row, col int, r rune) bool {
		e.GoTo(buffer.Pos{Row: row, Col: col})
		e.Buf.Insert(string(r))
		defer e.Buf.Undo()

		return StartsCompletion(e, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}}, "typing")
	}

	if !typed(0, 3, 'f') || !typed(0, 2, '.') || !typed(1, 2, 'n') {
		t.Fatal("words and dots open the list")
	}

	if typed(1, 2, ' ') || typed(2, 2, '3') {
		t.Fatal("spaces and numbers do not")
	}
}

func TestDotModeOnlyAllowsMembers(t *testing.T) {
	e := editor.New("a.ts", "xs.f\n", config.Default().Settings, nil)
	e.GoTo(buffer.Pos{Col: 4})

	if !StartsCompletion(e, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'f'}}, "dot") || StartsCompletion(e, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'f'}}, "off") {
		t.Fatal("after a dot: members still open the list; off: never")
	}
}
