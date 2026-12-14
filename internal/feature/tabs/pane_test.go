package tabs

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"tie/internal/ui"
	"tie/internal/ui/icons"
)

const tabsLeft = 10

func paneWithTabs(count int) *Model {
	p := barWithTabs(count)
	p.SetArea(ui.Area{X: tabsLeft, W: 100, H: 1})

	return p
}

func tabX(t *testing.T, p *Model, label string) int {
	t.Helper()
	row := ansi.Strip(p.View())
	at := strings.Index(row, label)

	if at < 0 {
		t.Fatalf("missing %q in %q", label, row)
	}

	return tabsLeft + ansi.StringWidth(row[:at])
}

func pressOn(x int) tea.MouseMsg {
	return tea.MouseMsg{X: x, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft}
}

func TestClickingATabPicksItAndItsCloseMarkAsksToClose(t *testing.T) {
	p := paneWithTabs(2)
	reply := p.Update(pressOn(tabX(t, p, "file00.go")))

	if len(reply.Msgs) != 1 || reply.Msgs[0] != (Picked{}) || p.Current().Path != "file00.go" {
		t.Fatalf("expected the first tab to be selected, got %v and %v", p.Current().Path, reply.Msgs)
	}

	reply = p.Update(pressOn(tabX(t, p, icons.UI().Close)))

	if len(reply.Msgs) != 1 || reply.Msgs[0] != (Closing{Index: 0}) {
		t.Fatalf("reply %+v, want the first tab asked to close", reply.Msgs)
	}
}

const trailingText = "XY"

func motionOn(x int) tea.MouseMsg {
	return tea.MouseMsg{X: x, Action: tea.MouseActionMotion, Button: tea.MouseButtonNone}
}

func dragOn(x int) tea.MouseMsg {
	return tea.MouseMsg{X: x, Action: tea.MouseActionMotion, Button: tea.MouseButtonLeft}
}

func TestDraggingATabOverAnotherSwapsThem(t *testing.T) {
	p := paneWithTabs(2)

	p.Update(pressOn(tabX(t, p, "file00.go")))
	p.Update(dragOn(tabX(t, p, "file01.go")))

	if tabX(t, p, "file00.go") < tabX(t, p, "file01.go") {
		t.Fatalf("expected the dragged tab to move after the other tab, got %q", ansi.Strip(p.View()))
	}
}

func TestClickingOutsideTheTabsDropsADrag(t *testing.T) {
	p := paneWithTabs(2)
	p.Update(pressOn(tabX(t, p, "file00.go")))
	p.Update(ui.Away(pressOn(0)))

	if p.Captures(dragOn(tabX(t, p, "file01.go"))) {
		t.Fatal("a click outside the tabs should end the tab drag")
	}
}

func TestPointerShowsAHandOnlyWhileOverATab(t *testing.T) {
	p := paneWithTabs(2)
	p.Update(motionOn(tabX(t, p, "file01.go")))

	if p.Pointer(tabX(t, p, "file01.go"), 0) != ui.PointerHand {
		t.Fatal("a hovered tab should show a hand")
	}

	p.Update(ui.Away(motionOn(0)))

	if p.Pointer(0, 0) != ui.PointerDefault {
		t.Fatal("leaving the tabs should clear the hover and the hand")
	}
}

func TestDoubleClickingAPreviewTabPinsIt(t *testing.T) {
	p := paneWithTabs(0)
	p.AddPreview(newEditor("preview.go"))
	x := tabX(t, p, "preview.go")
	p.Update(pressOn(x))
	p.Update(pressOn(x))

	if strings.Contains(p.View(), icons.UI().PreviewTab) {
		t.Fatal("a double-clicked preview tab should be pinned")
	}
}

func TestTrailingTextEndsTheBarWithinItsWidth(t *testing.T) {
	p := barWithTabs(2)
	p.trailing = func() string { return trailingText }
	p.SetArea(ui.Area{X: tabsLeft, W: barWidth, H: 1})
	view := p.View()

	if ansi.StringWidth(view) != barWidth || !strings.HasSuffix(view, trailingText) {
		t.Fatalf("bar %q: want %d columns ending in %s", ansi.Strip(view), barWidth, trailingText)
	}
}
