package tabs

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/ui"
)

type (
	Closing struct{ Index int }
	Picked  struct{}
)

func (p *Model) Captures(msg tea.MouseMsg) bool { return p.dragging() && !ui.IsClick(msg) }

func (p *Model) Update(msg tea.Msg) ui.Reply {
	switch msg := msg.(type) {
	case ui.Away:
		p.leave(tea.MouseMsg(msg))
	case tea.MouseMsg:
		return ui.Send(p.pointerInput(msg))
	}

	return ui.Reply{}
}

func (p *Model) leave(msg tea.MouseMsg) {
	if ui.IsClick(msg) {
		p.stopDrag()
	}

	p.clearHover()
}

func (p *Model) pointerInput(msg tea.MouseMsg) tea.Msg {
	x := msg.X - p.Area.X

	if p.Captures(msg) {
		p.drag(msg, x)

		return nil
	}

	p.leave(msg)

	switch click, i := p.mouse(msg, x); click {
	case closeRequested:
		return Closing{Index: i}
	case selected:
		if p.clicks.Register(i, time.Now(), p.cfg.Settings.MultiClick()) {
			p.pin(i)
		}

		return Picked{}
	}

	return nil
}

func (p *Model) Pointer(int, int) string { return ui.HandIf(p.hovered() >= 0) }
