package viewport

import (
	"fmt"

	"github.com/mattn/go-runewidth"

	"tie/config"
	"tie/internal/core/buffer"
)

type Viewport struct {
	Buf        *buffer.Buffer
	wrapped    wrappedLine
	top        vpos
	w, h, left int
	settings   config.Settings
}

func New(buf *buffer.Buffer, settings config.Settings) *Viewport {
	return &Viewport{Buf: buf, settings: settings}
}

func (m *Viewport) Height() int { return m.h }

func (m *Viewport) ApplySettings(s config.Settings) {
	m.settings, m.left, m.top = s, 0, vpos{row: m.top.row}
}

func (m *Viewport) SetSize(w, h int) { m.w, m.h = w, h }

// Includes leading padding, which a two-column icon and " 9+" use in full.
const MarkerWidth = 5

func (m *Viewport) LineDigits() int { return len(fmt.Sprint(len(m.Buf.Lines))) }

func (m *Viewport) GutterWidth() int { return m.LineDigits() + MarkerWidth + 4 }

func (m *Viewport) TextWidth() int { return max(1, m.w-m.GutterWidth()) }

func (m *Viewport) CellWidth(r rune, x int) int {
	switch r {
	case '\t':
		return m.settings.TabWidth - x%m.settings.TabWidth
	case '\r':
		return 0
	}

	return runewidth.RuneWidth(r)
}
