package app

const (
	pointerDefault = "default"
	pointerHand    = "pointer"
	pointerText    = "text"
	pointerResize  = "ew-resize"
)

func (m *Model) pointerAt(x, y int) string {
	switch {
	case m.palette != nil:
		return pointerDefault
	case m.menu != nil:
		return pointerIf(m.menu.HasItemAt(x, y))
	case m.settings != nil:
		return pointerIf(m.settingsClickableAt(x, y))
	}
	switch m.regionAt(x, y) {
	case regionGap:
		return pointerResize
	case regionMenuBar:
		_, onTitle := m.menuTitleAt(x)
		return pointerIf(onTitle || m.onPaletteButton(x, y))
	case regionTabBar:
		return pointerIf(m.tabs.Hovered() >= 0 || m.previews.OnSwitch(x))
	case regionStatusBar:
		return pointerIf(m.statusBar.ActionAt(x) != "")
	case regionTree:
		return pointerIf(m.tree.NodeAt(y-treeTop) >= 0)
	case regionEditor:
		if m.preview(m.activeEditor()) != nil {
			return pointerDefault
		}
		return pointerText
	}
	return pointerDefault
}

func pointerIf(clickable bool) string {
	if clickable {
		return pointerHand
	}
	return pointerDefault
}
