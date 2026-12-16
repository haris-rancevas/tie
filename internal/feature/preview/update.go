package preview

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/ui/fade"

	"tie/internal/feature/preview/internal/links"

	"tie/internal/feature/editor"
	"tie/internal/ui"
)

type (
	CopyCode struct{ Code string }

	Follow   struct{ Target string }
	External struct{ Target string }
)

type Slot struct {
	ui.Placed
	set     *Set
	current func() *editor.Model
}

func NewSlot(set *Set, current func() *editor.Model) *Slot { return &Slot{set: set, current: current} }

func (s *Slot) shown() (*Pane, *editor.Model) {
	e := s.current()

	return s.set.For(e), e
}

func (s *Slot) Update(msg tea.Msg) ui.Reply {
	p, e := s.shown()

	switch msg := msg.(type) {
	case tea.KeyMsg:
		p.Key(msg, e, s.Area.W, s.Area.H)
	case ui.Away:
		p.Leave()
	case tea.MouseMsg:
		return s.mouse(p, e, msg)
	}

	return ui.Reply{}
}

func (s *Slot) mouse(p *Pane, e *editor.Model, msg tea.MouseMsg) ui.Reply {
	local := msg
	local.X, local.Y = msg.X-s.Area.X, msg.Y-s.Area.Y

	p.Point(local.X, local.Y)

	if code, ok := p.CodeAt(local.X, local.Y); ok && ui.IsLeftClick(msg) {
		p.copied = code

		return ui.Send(CopyCode{Code: code})
	}

	target := p.Mouse(local, e, s.Area.W, s.Area.H)
	var reply []tea.Msg

	if ui.IsClick(msg) {
		reply = append(reply, ui.TakeFocus{})
	}

	if links.External(target) {
		reply = append(reply, External{Target: target})
	} else if target != "" {
		reply = append(reply, Follow{Target: links.Resolve(target, e.Path)})
	}

	return ui.Send(reply...)
}

func (s *Slot) View() string {
	p, e := s.shown()
	view := p.View(e, s.Area.W, s.Area.H)

	return fade.Rows(view, p.HiddenAbove(), p.HiddenBelow(s.Area.H), fade.NoRow)
}

type Switcher struct {
	ui.Placed
	set     *Set
	current func() *editor.Model
}

func NewSwitcher(set *Set, current func() *editor.Model) *Switcher {
	return &Switcher{set: set, current: current}
}

func (s *Switcher) Owns(x, y int) bool { return s.Placed.Owns(x, y) && s.set.OnSwitch(x) }

func (s *Switcher) Update(msg tea.Msg) ui.Reply {
	switch msg := msg.(type) {
	case tea.MouseMsg:
		s.set.SwitchMouse(msg, s.current())
	case ui.Away:
		s.set.LeaveSwitch()
	}

	return ui.Reply{}
}

func (s *Switcher) View() string {
	view := s.set.Switch(s.current(), s.Area.X+s.Area.W-switchMargin)

	if view == "" {
		return ""
	}

	return view + strings.Repeat(" ", switchMargin)
}

func (s *Slot) ClickableAt(x, y int) bool {
	p, _ := s.shown()
	_, onCode := p.CodeAt(x-s.Area.X, y-s.Area.Y)

	return onCode || p.LinkAt(x-s.Area.X, y-s.Area.Y) != ""
}

func (s *Switcher) ClickableAt(int, int) bool { return true }
