package window

import (
	"tie/internal/app/layout"
	"tie/internal/feature/explorer"
	"tie/internal/feature/menubar"
	"tie/internal/feature/tabs"
	"tie/internal/ui"
)

const (
	MenuBarHeight       = menubar.Height
	BarPadding          = menubar.Padding
	menuTitlePadding    = menubar.TitlePadding
	MinEditorWidth      = 30
	SidebarPadding      = BarPadding + menuTitlePadding
	SidebarEdgeMargin   = ui.EdgeMargin
	PaneGap             = 3
	headerGap           = 1
	footerGap           = 1
	statusBarRows       = 1
	BodyTop             = MenuBarHeight + headerGap
	sidebarHeaderHeight = explorer.HeaderHeight
	TreeTop             = BodyTop + sidebarHeaderHeight
	EditorTop           = BodyTop + breadcrumbsHeight
	breadcrumbsHeight   = sidebarHeaderHeight
)

func (m *Window) Resize() {
	if m.Settings != nil {
		m.Settings.SetSize(m.W, m.H, sidebarHeaderHeight)
	}

	p := m.Panes
	top := ui.Area{X: m.TabsX(), W: m.W - m.TabsX(), H: MenuBarHeight}
	main := ui.Area{X: m.EditorX(), Y: EditorTop, W: m.W - m.EditorX(), H: m.mainHeight()}
	footer := ui.Area{Y: m.StatusBarY(), W: m.W, H: statusBarRows}
	m.Docs.Assist.SetArea(main, MenuBarHeight, m.StatusBarY()-footerGap)
	p.Menu.SetArea(ui.Area{W: m.SidebarWidth(), H: MenuBarHeight})
	p.Gap.SetArea(ui.Area{X: m.SidebarWidth(), Y: m.handleTop(), W: PaneGap, H: m.HandleBottom() - m.handleTop()})
	m.Tree.SetArea(ui.Area{Y: BodyTop, W: m.SidebarWidth(), H: m.bodyHeight()})

	crumbsX := m.EditorX() + tabs.ContentOffset
	p.Crumbs.SetArea(ui.Area{X: crumbsX, Y: BodyTop, W: max(0, m.W-crumbsX), H: 1})

	for _, pane := range []ui.Pane{m.Docs.Tabs, p.Switcher} {
		pane.SetArea(top)
	}

	for _, pane := range m.mainPanes() {
		pane.SetArea(main)
	}

	for _, pane := range []ui.Pane{p.Find, p.Status} {
		pane.SetArea(footer)
	}

	for _, e := range m.Docs.Tabs.Documents() {
		e.SetSize(main.W, main.H)
	}
}

func (m *Window) SidebarWidth() int {
	return m.clampSidebar(m.Cfg.Settings.SidebarWidth)
}

func (m *Window) clampSidebar(width int) int {
	return max(m.MinSidebarWidth(), min(width, m.W-PaneGap-MinEditorWidth))
}

func (m *Window) MinSidebarWidth() int { return m.MenuBar.MinWidth() + SidebarEdgeMargin }

func (m *Window) EditorX() int { return m.SidebarWidth() + PaneGap }

func (m *Window) TabsX() int { return m.EditorX() }

func (m *Window) bodyHeight() int { return max(0, m.H-BodyTop-footerGap-1) }

func (m *Window) mainHeight() int { return max(0, m.bodyHeight()-breadcrumbsHeight) }

func (m *Window) StatusBarY() int { return m.H - statusBarRows }

func (m *Window) HandleX() int { return m.SidebarWidth() + PaneGap/2 }

func (m *Window) handleTop() int { return 0 }

func (m *Window) HandleBottom() int { return BodyTop + m.bodyHeight() }

func (m *Window) ResizeSidebar(change layout.Resize) {
	m.Cfg.Settings.SidebarWidth = m.clampSidebar(change.Width)
	m.Resize()

	if change.Finished {
		m.saveSettings(m.Cfg.Settings)
	}
}
