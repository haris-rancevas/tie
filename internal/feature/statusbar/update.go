package statusbar

import (
	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/ui"
)

func (p *Model) Update(msg tea.Msg) ui.Reply {
	switch msg := msg.(type) {
	case Context:
		p.context = msg
	case ui.Away:
		p.bar.ClearHover()
	case tea.MouseMsg:
		msg.X -= p.Area.X

		return ui.Send(p.mouse(msg))
	}

	return ui.Reply{}
}

func (p *Model) mouse(msg tea.MouseMsg) tea.Msg {
	p.bar.ClearHover()
	p.bar.Hover(msg.X)

	if action := p.bar.ActionAt(msg.X); ui.IsLeftClick(msg) && action != "" {
		return Run{Action: action}
	}

	return nil
}

func (p *Model) ClickableAt(x, _ int) bool { return p.bar.ActionAt(x-p.Area.X) != "" }
