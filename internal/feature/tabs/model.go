package tabs

import (
	"slices"

	"tie/config"
	"tie/internal/feature/editor"
	"tie/internal/ui"
)

const (
	// The close button takes the icon's place, two columns after the pill's rounded end.
	closeAreaStart, closeAreaEnd = ContentOffset, ContentOffset + 2
	// ContentOffset is where a tab's icon starts: the pill's rounded end is its padding, as in a Pierre Trees row.
	ContentOffset = 1
	// iconGap sits between the icon and the name, like Pierre's 6px row gap.
	iconGap       = " "
	none          = -1
	scrollColumns = 4
	badgeGap      = " "
)

type click int

const (
	noClick click = iota
	selected
	closeRequested
)

type Model struct {
	ui.Placed
	cfg      *config.Config
	trailing func() string
	clicks   ui.DoubleClick
	editors  []*editor.Model
	active   int
	hover    int
	dragged  int
	preview  int
	offset   int
	follow   bool
	width    int
	spans    []ui.Span
}

func New(cfg *config.Config, trailing func() string) *Model {
	return &Model{cfg: cfg, trailing: trailing, hover: none, dragged: none, preview: none, follow: true}
}

func (b *Model) Current() *editor.Model {
	if len(b.editors) == 0 {
		return nil
	}

	return b.editors[b.active]
}

func (b *Model) Add(e *editor.Model) {
	b.editors = append(b.editors, e)
	b.active = len(b.editors) - 1
}

func (b *Model) AddPreview(e *editor.Model) (replaced *editor.Model) {
	b.PinEdited()

	if b.preview == none {
		b.Add(e)
		b.preview = b.active

		return nil
	}

	replaced = b.editors[b.preview]
	b.editors[b.preview] = e
	b.active = b.preview

	return replaced
}

func (b *Model) IsPreview(i int) bool { return i == b.preview && i != none }

func (b *Model) pin(i int) {
	if b.IsPreview(i) {
		b.preview = none
	}
}

func (b *Model) Find(path string) (int, bool) {
	i := slices.IndexFunc(b.editors, func(e *editor.Model) bool { return e.Path == path })

	return i, i >= 0
}

func (b *Model) Remove(i int) {
	b.editors = slices.Delete(b.editors, i, i+1)

	switch {
	case b.preview == i:
		b.preview = none
	case b.preview > i:
		b.preview--
	}

	if b.active >= i {
		b.active = max(0, b.active-1)
	}
}

func (b *Model) Next() { b.active = (b.active + 1) % len(b.editors) }

func (b *Model) FollowActive() { b.follow = true }

func (b *Model) clearHover() { b.hover = none }

func (b *Model) dragging() bool { return b.dragged != none }

func (b *Model) stopDrag() { b.dragged = none }

func (b *Model) PinEdited() {
	if b.preview != none && b.editors[b.preview].Buf.Dirty {
		b.preview = none
	}
}

func (b *Model) Select(path string, preview bool) bool {
	i, found := b.Find(path)

	if !found {
		return false
	}

	b.active = i

	if !preview {
		b.pin(i)
	}

	return true
}

func (b *Model) Documents() []*editor.Model { return slices.Clone(b.editors) }
func (b *Model) Index() int                 { return b.active }
