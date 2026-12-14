package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

type recordingPane struct {
	Placed
	capturing bool
	got       []tea.Msg
}

type answered struct{ to tea.Msg }

func (p *recordingPane) Captures(tea.MouseMsg) bool { return p.capturing }

func (p *recordingPane) Update(msg tea.Msg) Reply {
	p.got = append(p.got, msg)

	return Reply{Msgs: []tea.Msg{answered{msg}}}
}

func (p *recordingPane) View() string { return "" }

func (p *recordingPane) Pointer(int, int) string { return "" }

type delivery struct {
	from  Pane
	reply Reply
}

var (
	leftHalf  = Area{X: 0, Y: 0, W: 10, H: 5}
	rightHalf = Area{X: 10, Y: 0, W: 10, H: 5}
)

func sideBySide() (left, right *recordingPane) {
	left, right = &recordingPane{}, &recordingPane{}
	left.SetArea(leftHalf)
	right.SetArea(rightHalf)

	return left, right
}

func pressAt(x, y int) tea.MouseMsg {
	return tea.MouseMsg{X: x, Y: y, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft}
}

func route(panes []Pane, msg tea.MouseMsg) []delivery {
	var delivered []delivery

	ResolveMouse(panes, msg).Deliver(func(from Pane, reply Reply) tea.Cmd {
		delivered = append(delivered, delivery{from, reply})

		return nil
	})

	return delivered
}

func TestMouseGoesToThePaneOwningThePoint(t *testing.T) {
	left, right := sideBySide()
	press := pressAt(12, 1)
	route([]Pane{left, right}, press)

	if len(right.got) != 1 || right.got[0] != press {
		t.Fatalf("the pane under the pointer got %v, want the press", right.got)
	}
}

func TestPanesAwayFromThePointerHearItLeave(t *testing.T) {
	left, right := sideBySide()
	press := pressAt(12, 1)
	route([]Pane{left, right}, press)

	if len(left.got) != 1 || left.got[0] != Away(press) {
		t.Fatalf("the pane away from the pointer got %v, want Away", left.got)
	}
}

func TestOutsideEveryPaneAllHearThePointerLeave(t *testing.T) {
	left, right := sideBySide()
	press := pressAt(30, 1)
	route([]Pane{left, right}, press)

	for _, p := range []*recordingPane{left, right} {
		if len(p.got) != 1 || p.got[0] != Away(press) {
			t.Fatalf("a pane got %v, want Away", p.got)
		}
	}
}

func TestACapturingPaneGetsTheMouseWhereverItIs(t *testing.T) {
	left, right := sideBySide()
	left.capturing = true
	drag := tea.MouseMsg{X: 12, Y: 1, Action: tea.MouseActionMotion, Button: tea.MouseButtonLeft}
	route([]Pane{left, right}, drag)

	if len(left.got) != 1 || left.got[0] != drag || len(right.got) != 0 {
		t.Fatalf("capturing pane got %v, the pane under the pointer got %v", left.got, right.got)
	}
}

func TestPaneAtNamesTheOwnerOrNone(t *testing.T) {
	left, right := sideBySide()
	panes := []Pane{left, right}

	if PaneAt(panes, 3, 1) != left || PaneAt(panes, 30, 1) != nil {
		t.Fatal("PaneAt should name the pane under the point, or none outside every pane")
	}
}

func TestEveryReplyReachesTheHandlerWithItsSenderLeaversFirst(t *testing.T) {
	left, right := sideBySide()
	press := pressAt(12, 1)
	delivered := route([]Pane{right, left}, press)

	if len(delivered) != 2 || delivered[0].from != left || delivered[1].from != right {
		t.Fatalf("deliveries %+v, want the leaving pane's reply first, then the owner's", delivered)
	}

	if got := delivered[1].reply.Msgs; len(got) != 1 || got[0] != (answered{press}) {
		t.Fatalf("owner's reply %v, want its answer to the press", got)
	}
}

func TestHandlerCommandsComeBackFromRoute(t *testing.T) {
	left, right := sideBySide()
	done := func() tea.Msg { return nil }
	cmd := ResolveMouse([]Pane{left, right}, pressAt(12, 1)).Deliver(func(Pane, Reply) tea.Cmd { return done })

	if cmd == nil {
		t.Fatal("the handler's commands should come back from Route")
	}
}

func TestMouseRouteKeepsCaptureDecisionThroughDelivery(t *testing.T) {
	left, right := sideBySide()
	left.capturing = true
	press := pressAt(12, 1)
	route := ResolveMouse([]Pane{left, right}, press)
	if route.AwayFrom(right) {
		t.Fatal("capture must suppress leave notifications")
	}
	left.capturing = false
	route.Deliver(func(Pane, Reply) tea.Cmd { return nil })
	if len(left.got) != 1 || left.got[0] != press || len(right.got) != 0 {
		t.Fatal("delivery changed the resolved target")
	}
	next := ResolveMouse([]Pane{left, right}, press)
	if !next.AwayFrom(left) || next.AwayFrom(right) {
		t.Fatal("next event should use current capture state")
	}
}
