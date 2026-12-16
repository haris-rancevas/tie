package menubar

import (
	"tie/internal/ui"
)

const (
	Height       = 1
	Padding      = 1
	TitlePadding = 2
	none         = -1
	paletteIndex = -2
)

type Model struct {
	ui.Placed
	titles  []string
	hover   int
	open    int
	areas   []ui.Span
	palette ui.Span
}

func New(titles []string) Model { return Model{titles: titles, hover: none, open: none} }

func (b *Model) titleAt(x int) (int, bool) {
	for i, area := range b.areas {
		if area.Contains(x) {
			return i, true
		}
	}

	return none, false
}

func (b *Model) ClickableAt(x, _ int) bool {
	_, onTitle := b.titleAt(x)

	return onTitle || b.palette.Contains(x)
}
