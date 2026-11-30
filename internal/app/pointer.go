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
		return pointerIf(m.settings == nil && m.statusBar.ActionAt(x) != "")
	case regionTree:
		return pointerIf(m.onSettingsBack(x, y) || m.sidebarItemAt(y))
	case regionSettings:
		return pointerIf(m.settings.ClickableAt(x-m.editorX()-sidebarPadding, y-bodyTop))
	case regionEditor:
		if m.preview(m.activeEditor()) != nil {
			return pointerDefault
		}
		return pointerText
	}
	return pointerDefault
}

func (m *Model) sidebarItemAt(y int) bool {
	if m.settings != nil {
		return y-treeTop >= 0 && y-treeTop < m.settings.SectionCount()
	}
	return m.tree.NodeAt(y-treeTop) >= 0
}

func pointerIf(clickable bool) string {
	if clickable {
		return pointerHand
	}
	return pointerDefault
}
