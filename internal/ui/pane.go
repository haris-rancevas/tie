package ui

import tea "github.com/charmbracelet/bubbletea"

const EdgeMargin = 1

type Area struct{ X, Y, W, H int }

func (a Area) Contains(x, y int) bool { return x >= a.X && x < a.X+a.W && y >= a.Y && y < a.Y+a.H }

type (
	Away      tea.MouseMsg
	TakeFocus struct{}
)

type Reply struct {
	Cmd  tea.Cmd
	Msgs []tea.Msg
}

func Send(msgs ...tea.Msg) Reply { return Reply{Msgs: msgs} }

func Run(cmd tea.Cmd) Reply { return Reply{Cmd: cmd} }

type Pane interface {
	SetArea(area Area)
	Owns(x, y int) bool
	Captures(msg tea.MouseMsg) bool
	Update(msg tea.Msg) Reply
	View() string
}

// Clickable is a pane that knows whether a click at a point does something, so the pointer can turn into a hand there.
type Clickable interface{ ClickableAt(x, y int) bool }

type Placed struct{ Area Area }

func (p *Placed) SetArea(area Area) { p.Area = area }

func (p *Placed) Owns(x, y int) bool { return p.Area.Contains(x, y) }

func (p *Placed) Captures(tea.MouseMsg) bool { return false }

func PaneAt(panes []Pane, x, y int) Pane {
	for _, p := range panes {
		if p.Owns(x, y) {
			return p
		}
	}

	return nil
}

type MouseRoute struct {
	panes    []Pane
	msg      tea.MouseMsg
	owner    Pane
	captured bool
}

func ResolveMouse(panes []Pane, msg tea.MouseMsg) MouseRoute {
	for _, p := range panes {
		if p.Captures(msg) {
			return MouseRoute{panes: panes, msg: msg, owner: p, captured: true}
		}
	}
	return MouseRoute{panes: panes, msg: msg, owner: PaneAt(panes, msg.X, msg.Y)}
}

func (r MouseRoute) AwayFrom(p Pane) bool { return !r.captured && r.owner != p }

func (r MouseRoute) Deliver(handle func(from Pane, reply Reply) tea.Cmd) tea.Cmd {
	if r.captured {
		return handle(r.owner, r.owner.Update(r.msg))
	}
	cmds := make([]tea.Cmd, 0, len(r.panes))
	for _, p := range r.panes {
		if p != r.owner {
			cmds = append(cmds, handle(p, p.Update(Away(r.msg))))
		}
	}
	if r.owner != nil {
		cmds = append(cmds, handle(r.owner, r.owner.Update(r.msg)))
	}
	return tea.Batch(cmds...)
}
