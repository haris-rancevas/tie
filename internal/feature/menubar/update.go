package menubar

import (
	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/ui"
)

const (
	buttonGap   = 4
	buttonWidth = 1
)

type (
	OpenMenu    struct{ Index, X int }
	Closed      struct{}
	Switch      struct{ X int }
	OpenPalette struct{}
)

type button struct {
	x     int
	hover bool
}

func (b *Model) Pointer(x, _ int) string {
	_, onTitle := b.titleAt(x)

	return ui.HandIf(onTitle || b.button.at(x))
}

func (b *Model) Update(msg tea.Msg) ui.Reply {
	switch msg := msg.(type) {
	case Closed:
		b.open = none
	case Switch:
		return ui.Send(b.toggle(msg.X))
	case ui.Away:
		b.leave()
	case tea.MouseMsg:
		return ui.Send(b.mouse(msg))
	}

	return ui.Reply{}
}

func (b *Model) leave() { b.hover, b.button.hover = none, false }

func (b *Model) mouse(msg tea.MouseMsg) tea.Msg {
	b.leave()

	if b.button.at(msg.X) {
		b.button.hover = true

		return clickedOn(msg, OpenPalette{})
	}

	i, onTitle := b.titleAt(msg.X)
	b.hover = i

	if !onTitle {
		return nil
	}

	if ui.IsLeftClick(msg) {
		return b.toggle(msg.X)
	}

	return nil
}

func clickedOn(msg tea.MouseMsg, opened tea.Msg) tea.Msg {
	if ui.IsLeftClick(msg) {
		return opened
	}

	return nil
}

func (b button) at(x int) bool { return x == b.x }

func (b *Model) toggle(x int) tea.Msg {
	previous := b.open
	b.open = none
	i, hit := b.titleAt(x)

	if !hit || previous == i {
		return nil
	}

	b.open = i

	return OpenMenu{Index: i, X: b.areas[i].Start}
}
