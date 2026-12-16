package tabs

import (
	"slices"

	tea "github.com/charmbracelet/bubbletea"
)

func (b *Model) at(x int) (int, bool) {
	if x < 0 || x >= b.width {
		return none, false
	}

	for i, span := range b.spans {
		if span.Contains(x) {
			return i, true
		}
	}

	return none, false
}

func (b *Model) mouse(msg tea.MouseMsg, x int) (click, int) {
	if step, isWheel := wheelStep(msg); isWheel {
		b.scroll(step)

		return noClick, none
	}

	i, onTab := b.at(x)
	b.hover = i

	if !onTab || msg.Action != tea.MouseActionPress {
		return noClick, none
	}

	switch {
	case msg.Button == tea.MouseButtonMiddle, b.onCloseButton(i, x):
		return closeRequested, i
	case msg.Button == tea.MouseButtonLeft:
		b.active, b.dragged, b.follow = i, i, true

		return selected, i
	}

	return noClick, none
}

func (b *Model) onCloseButton(i, x int) bool {
	offset := x - b.spans[i].Start

	return offset >= closeAreaStart && offset < closeAreaEnd
}

func (b *Model) drag(msg tea.MouseMsg, x int) {
	if msg.Action == tea.MouseActionRelease {
		b.dragged = none

		return
	}

	if target, onTab := b.at(x); onTab && target != b.dragged {
		b.move(b.dragged, target)
	}
}

func (b *Model) move(from, to int) {
	if b.preview == from {
		b.preview = to
	} else if b.preview != none {
		b.preview = slices.Index(slices.Insert(slices.Delete(slices.Clone(b.editors), from, from+1), to, b.editors[from]), b.editors[b.preview])
	}

	e := b.editors[from]
	b.editors = slices.Insert(slices.Delete(b.editors, from, from+1), to, e)
	b.active, b.dragged, b.follow = to, to, true
}

func wheelStep(msg tea.MouseMsg) (int, bool) {
	switch msg.Button {
	case tea.MouseButtonWheelUp, tea.MouseButtonWheelLeft:
		return -1, true
	case tea.MouseButtonWheelDown, tea.MouseButtonWheelRight:
		return 1, true
	}

	return 0, false
}

func (b *Model) scroll(step int) {
	b.follow = false
	b.offset += step * scrollColumns
}

func (b *Model) ClickableAt(x, _ int) bool {
	_, onTab := b.at(x - b.Area.X)

	return onTab
}
