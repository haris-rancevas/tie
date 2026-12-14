package window

import "tie/internal/ui/overlay"

func (m *Window) withOverlay(screen string) string {
	switch {
	case m.Confirm != nil:
		x, y := m.Confirm.Position()

		return overlay.Draw(screen, m.Confirm.View(), x, y)
	case m.Menu != nil:
		return overlay.Draw(screen, m.Menu.View(), m.Menu.X, m.Menu.Y)
	case m.Palette != nil:
		return m.placePalette(screen)
	}

	return m.Docs.Assist.Overlay(screen)
}

func (m *Window) placePalette(screen string) string {
	width := min(paletteWidth, m.W-paletteMargin)
	x, y := (m.W-width)/2, MenuBarHeight
	m.Palette.SetBounds(x, y, width, min(paletteHeight, m.H-MenuBarHeight-footerGap-1))

	return overlay.Draw(screen, m.Palette.View(), x, y)
}

const paletteMargin = 4

const paletteWidth = 80

const paletteHeight = 18
