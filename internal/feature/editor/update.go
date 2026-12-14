package editor

import (
	tea "github.com/charmbracelet/bubbletea"

	"tie/config"
	"tie/internal/core/buffer"
	"tie/internal/feature/editor/internal/input"
	"tie/internal/ui"
)

const emptyText = "Nothing here"

type (
	Hover struct {
		Pos  buffer.Pos
		X, Y int
	}

	HoverOff   struct{}
	Definition struct{ Pos buffer.Pos }
	Typed      struct{ Key tea.KeyMsg }
)

type Pane struct {
	ui.Placed
	languages config.Languages
	current   func() *Model
	focused   func() bool
}

func NewPane(languages config.Languages, current func() *Model, focused func() bool) *Pane {
	return &Pane{languages: languages, current: current, focused: focused}
}

func (p *Pane) Owns(x, y int) bool { return p.Placed.Owns(x, y) && p.current() != nil }

func (p *Pane) Captures(msg tea.MouseMsg) bool {
	e := p.current()

	return e != nil && e.pointer.Dragging && !ui.IsClick(msg)
}

func (p *Pane) Update(msg tea.Msg) ui.Reply {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		p.current().Key(msg)

		return ui.Send(Typed{Key: msg})
	case tea.MouseMsg:
		return p.mouse(msg)
	}

	return ui.Reply{}
}

func (p *Pane) mouse(msg tea.MouseMsg) ui.Reply {
	e := p.current()
	local := msg
	local.X, local.Y = msg.X-p.Area.X, msg.Y-p.Area.Y

	if p.Captures(msg) {
		e.mouse(local)

		return ui.Reply{}
	}

	pos, onText := e.screen.TextPosAt(local.X, local.Y)
	e.screen.ClearLink()

	switch {
	case !ui.IsPointerMove(msg):
		return e.clickAt(msg, local, pos, onText)
	case !onText:
		return ui.Send(HoverOff{})
	case input.DefinitionModifierHeld(e.keymap, msg):
		if start, end, ok := input.DefinitionTarget(p.languages, e.Path, e.Buf, pos); ok {
			e.screen.SetLink(start, end)
		}

		return ui.Send(HoverOff{})
	}

	return ui.Send(Hover{Pos: pos, X: msg.X, Y: msg.Y})
}

func (m *Model) clickAt(msg, local tea.MouseMsg, pos buffer.Pos, onText bool) ui.Reply {
	if onText && ui.IsLeftClick(msg) && input.DefinitionModifierHeld(m.keymap, msg) {
		m.GoTo(pos)

		return ui.Send(HoverOff{}, ui.TakeFocus{}, Definition{Pos: pos})
	}

	m.mouse(local)

	if ui.IsClick(msg) {
		return ui.Send(HoverOff{}, ui.TakeFocus{})
	}

	return ui.Send(HoverOff{})
}

func (p *Pane) Pointer(int, int) string { return ui.PointerText }

func (m *Model) target() input.Target { return input.Target{Buf: m.Buf, Height: m.screen.Height()} }

func (m *Model) Run(action string) {
	if m.target().Run(action) {
		m.screen.Follow()
	}
}

func (m *Model) Key(msg tea.KeyMsg) {
	if m.target().Key(msg, m.keymap) {
		m.screen.Follow()
	}
}

func (m *Model) Indentation() string { return m.target().Indentation() }

func (m *Model) mouse(msg tea.MouseMsg) { m.pointer.Handle(m.screen.Viewport, m.settings, msg) }
