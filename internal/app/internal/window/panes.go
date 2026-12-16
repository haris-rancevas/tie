package window

import (
	"tie/internal/app/layout"
	"tie/internal/feature/breadcrumbs"
	"tie/internal/feature/editor"
	"tie/internal/feature/find"
	"tie/internal/feature/preview"
	"tie/internal/feature/statusbar"
	"tie/internal/ui"
	"tie/internal/ui/media"
)

type focus int

const (
	FocusTree focus = iota
	FocusEditor
	FocusFind
)

type paneSet struct {
	Menu ui.Pane

	Switcher *preview.Switcher
	Crumbs   *breadcrumbs.Model
	Gap      *layout.Divider

	editor  *editor.Pane
	preview *preview.Slot
	viewer  *media.Slot
	Find    *find.Model
	Status  *statusbar.Model
}

func newPaneSet(m *Window) paneSet {
	return paneSet{
		Menu:     &m.MenuBar,
		Switcher: preview.NewSwitcher(m.Docs.Previews, m.Docs.Current),
		Crumbs:   breadcrumbs.New(m.Root, m.currentPath, func() bool { return m.Menu != nil && m.Menu == m.CrumbMenu }),
		Gap:      layout.NewDivider(),

		editor:  editor.NewPane(m.Cfg.Languages, m.Docs.Current, func() bool { return m.Focus != FocusTree }),
		preview: preview.NewSlot(m.Docs.Previews, m.Docs.Current),
		viewer:  media.NewSlot(func() *media.Viewer { return m.Docs.Viewer(m.Docs.Current()) }),
		Find:    find.New(m.findPosition, func() bool { return m.Focus == FocusFind }),
		Status:  statusbar.New(m.Cfg),
	}
}

func (m *Window) currentPath() string {
	if e := m.Docs.Current(); e != nil {
		return e.Path
	}

	return ""
}

func (m *Window) mainPanes() []ui.Pane {
	return []ui.Pane{m.Panes.editor, m.Panes.preview, m.Panes.viewer}
}

func (m *Window) MainPane() ui.Pane {
	e := m.Docs.Current()

	switch {
	case m.Docs.Viewer(e) != nil:
		return m.Panes.viewer
	case m.Docs.Previews.For(e) != nil:
		return m.Panes.preview
	}

	return m.Panes.editor
}

func (m *Window) ByPriority() []ui.Pane {
	p := m.Panes

	return []ui.Pane{p.Find, p.Status, p.Gap, p.Menu, p.Switcher, m.Docs.Tabs, p.Crumbs, m.Tree, m.MainPane()}
}

func (m *Window) FocusedPane() ui.Pane {
	if m.Focus == FocusTree {
		return m.Tree
	}

	return m.MainPane()
}

func (m *Window) SetFocus(f focus) {
	if f != FocusTree && m.Docs.Current() == nil {
		f = FocusTree
	}

	m.Focus = f
}

func (m *Window) ToggleTreeFocus() {
	if m.Focus == FocusTree {
		m.SetFocus(FocusEditor)
	} else {
		m.SetFocus(FocusTree)
	}
}

func (m *Window) findStep(query string, back bool) {
	e := m.Docs.Current()

	if p := m.Docs.Previews.For(e); p != nil {
		p.Find(query, back, e, m.W-m.EditorX(), m.mainHeight())

		return
	}

	e.FindNext(query, back)
}

func (m *Window) findPosition(query string) (current, total int) {
	e := m.Docs.Current()

	if p := m.Docs.Previews.For(e); p != nil {
		return p.MatchPosition(query)
	}

	return e.MatchPosition(query)
}

func (m *Window) RunFindAction(result find.Result) {
	action, query := result.Action, result.Query
	e := m.Docs.Current()

	switch action {
	case find.Close:
		e.HighlightMatches("")
		m.SetFocus(FocusEditor)
	case find.Next, find.Previous:
		m.findStep(query, action == find.Previous)
	case find.Edited:
		e.HighlightMatches(query)
	}
}
