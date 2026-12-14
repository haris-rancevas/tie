package menubar

import (
	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/ui"
)

const (
	buttonGap   = 2
	buttonWidth = 3
)

type (
	OpenMenu    struct{ Index, X int }
	Closed      struct{}
	Switch      struct{ X int }
	OpenPalette struct{}
)

func (b *Model) Update(msg tea.Msg) ui.Reply {
	switch msg := msg.(type) {
	case Closed:
		b.open, b.hover = none, none
	case Switch:
		return ui.Send(b.toggle(msg.X))
	case ui.Away:
		b.hover = none
	case tea.MouseMsg:
		return ui.Send(b.mouse(msg))
	}

	return ui.Reply{}
}

func (b *Model) mouse(msg tea.MouseMsg) tea.Msg {
	if ui.IsLeftClick(msg) {
		return b.toggle(msg.X)
	}
	b.hover, _ = b.titleAt(msg.X)
	if b.palette.Contains(msg.X) {
		b.hover = paletteIndex
	}
	return nil
}

func (b *Model) toggle(x int) tea.Msg {
	previous := b.open
	b.open, b.hover = none, none
	if b.palette.Contains(x) {
		b.open = paletteIndex
		return OpenPalette{}
	}
	i, hit := b.titleAt(x)

	if !hit || previous == i {
		return nil
	}

	b.open = i

	return OpenMenu{Index: i, X: b.areas[i].Start}
}
