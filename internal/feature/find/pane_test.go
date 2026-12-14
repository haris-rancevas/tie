package find

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"tie/internal/ui"
	"tie/internal/ui/icons"
)

func noPosition(string) (int, int) { return 0, 0 }

func focusedPane() *Model {
	p := New(noPosition, func() bool { return true })
	p.SetArea(ui.Area{X: 9, W: width, H: 1})

	return p
}

func nextArrowX(p *Model) int {
	bar := ansi.Strip(p.View())

	return p.Area.X + ansi.StringWidth(bar[:strings.Index(bar, icons.UI().FindNext)])
}

func TestTheFindBarOwnsTheFooterOnlyWhileFocused(t *testing.T) {
	focused := false
	p := New(func(string) (int, int) { return 0, 0 }, func() bool { return focused })
	p.SetArea(ui.Area{W: 80, H: 1})

	if p.Owns(1, 0) {
		t.Fatal("an unfocused find bar should leave the footer to the status bar")
	}

	focused = true

	if !p.Owns(1, 0) {
		t.Fatal("a focused find bar owns the footer")
	}
}

func TestFindBarPointsAHandOnlyAtItsArrows(t *testing.T) {
	p := focusedPane()

	if p.Pointer(nextArrowX(p), 0) != ui.PointerHand || p.Pointer(p.Area.X, 0) != ui.PointerDefault {
		t.Fatal("the arrows should show a hand, the query the default pointer")
	}
}

func TestTypingAndSteppingUseTheSameQuery(t *testing.T) {
	p := focusedPane()
	p.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("café")})
	p.Update(tea.KeyMsg{Type: tea.KeyBackspace})

	if !strings.Contains(ansi.Strip(p.View()), "Find: caf█") {
		t.Fatalf("edited query missing from %q", p.View())
	}

	reply := p.Update(tea.MouseMsg{X: nextArrowX(p), Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})

	if len(reply.Msgs) != 1 || reply.Msgs[0] != (Result{Action: Next, Query: "caf"}) {
		t.Fatalf("next arrow should search for the edited text, got %v", reply.Msgs)
	}
}
