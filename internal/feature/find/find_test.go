package find

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"tie/internal/ui"
	"tie/internal/ui/icons"
)

const width = 80

func TestFindReportsTheVisibleQuery(t *testing.T) {
	p := focusedPane()
	p.Update(Open{Query: "foo"})

	for key, action := range map[tea.KeyType]Action{tea.KeyEnter: Next, tea.KeyDown: Next, tea.KeyUp: Previous} {
		reply := p.Update(tea.KeyMsg{Type: key})

		if len(reply.Msgs) != 1 || reply.Msgs[0] != (Result{Action: action, Query: "foo"}) {
			t.Errorf("%v gave %v", key, reply.Msgs)
		}
	}

	reply := p.Update(tea.KeyMsg{Type: tea.KeyEsc})

	if len(reply.Msgs) != 1 || reply.Msgs[0] != (Result{Action: Close}) || strings.Contains(p.View(), "foo") {
		t.Fatal("escape should close and clear the query")
	}
}

func TestTheCountSaysWhichMatchIsShown(t *testing.T) {
	counts := map[string][2]int{"No matches": {0, 0}, "1 match": {0, 1}, "3 matches": {0, 3}, "2 of 3": {2, 3}}

	for want, at := range counts {
		p := New(func(string) (int, int) { return at[0], at[1] }, func() bool { return true })
		p.SetArea(ui.Area{W: width, H: 1})
		p.Update(Open{Query: "foo"})

		if got := ansi.Strip(p.View()); !strings.Contains(got, "Find: foo") || !strings.Contains(got, want) {
			t.Errorf("bar %q lacks %q", got, want)
		}
	}
}

func TestOnlyArrowsStep(t *testing.T) {
	p := focusedPane()
	bar := ansi.Strip(p.View())
	previous := p.Area.X + ansi.StringWidth(bar[:strings.Index(bar, icons.UI().FindPrevious)])
	click := func(x int) ui.Reply {
		return p.Update(tea.MouseMsg{X: x, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	}

	reply := click(previous)

	if len(reply.Msgs) != 1 || reply.Msgs[0] != (Result{Action: Previous}) || len(click(p.Area.X).Msgs) != 0 {
		t.Fatal("previous arrow should step back and empty space should do nothing")
	}
}
