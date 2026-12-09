package app

import (
	"strings"
	"testing"
)

const (
	labelNearestGap = 1
	notFound        = -1
	menuTitleX      = 2
)

func labelColumn(m *Model, y int, label string) int {
	line := screenLines(m)[y]
	i := strings.Index(line, label)

	if i < 0 {
		return notFound
	}

	return len([]rune(line[:i]))
}

func treePointerX(m *Model) int {
	return m.sidebarWidth() - sidebarCellLimit - labelNearestGap
}

func TestDragShowsNoHoverOnATreeRowThatIsNotTheDropTarget(t *testing.T) {
	useTrueColor(t)
	m, _ := dragProject(t)
	readmeY := mustTreeRow(t, m, readmeFile)
	nameEnd := labelColumn(m, readmeY, readmeFile) + len(readmeFile)
	plain := treeRowLookUpTo(m, readmeY, nameEnd)
	pressRow(t, m, notesFile)
	dragTo(m, treePointerX(m), readmeY)
	readmeNowY := mustTreeRow(t, m, readmeFile)

	if treeRowLookUpTo(m, readmeNowY, nameEnd) != plain {
		t.Fatal("dragging over readme.md, which is not a drop target, should not hover it")
	}
}

func TestTreeHoverIsClearAfterReleaseOutsideTheExplorerAndReturnsOnHover(t *testing.T) {
	useTrueColor(t)
	m, _ := dragProject(t)
	readmeY := mustTreeRow(t, m, readmeFile)
	plain := treeRowLook(m, readmeY)
	moveTo(m, dragColumn, readmeY)
	hovered := treeRowLook(m, readmeY)
	outsideX, outsideY := outsideExplorer(m)
	moveTo(m, outsideX, outsideY)
	pressRow(t, m, notesFile)
	dragTo(m, treePointerX(m), readmeY)
	dragOutsideAndRelease(m)

	if treeRowLook(m, readmeY) != plain {
		t.Fatal("after releasing in the editor, readme.md should not keep a hover from the drag")
	}

	moveTo(m, dragColumn, readmeY)

	if treeRowLook(m, readmeY) != hovered {
		t.Fatal("after release, hovering readme.md should highlight it again")
	}
}

func TestDragShowsNoHoverOnATabOrItsCloseMark(t *testing.T) {
	m, _ := dragProject(t)
	clickRow(t, m, readmeFile)
	plain := m.tabs.Label(0)
	pressRow(t, m, notesFile)
	dragTo(m, tabCenter(m, 0), tabBarY)

	if m.tabs.Hovered() != notFound || m.tabs.Label(0) != plain {
		t.Fatal("dragging over the readme.md tab should not hover it or its close mark")
	}

	x, y := outsideExplorer(m)
	releaseAt(m, x, y)
	moveTo(m, tabCenter(m, 0), tabBarY)

	if m.tabs.Hovered() != 0 {
		t.Fatal("after release, hovering the tab should highlight it again")
	}
}

func TestDragShowsNoHoverOnAMenuTitle(t *testing.T) {
	useTrueColor(t)
	m, _ := dragProject(t)
	plain := m.menuBarView()
	pressRow(t, m, notesFile)
	dragTo(m, menuTitleX, 0)

	if m.menuBarView() != plain {
		t.Fatal("dragging over a menu title should not highlight it")
	}

	x, y := outsideExplorer(m)
	releaseAt(m, x, y)
	moveTo(m, menuTitleX, 0)

	if m.menuBarView() == plain {
		t.Fatal("after release, hovering a menu title should highlight it again")
	}
}

func statusPathX(t *testing.T, m *Model) int {
	t.Helper()
	line := statusLine(m)
	i := strings.Index(line, readmeFile)

	if i < 0 {
		t.Fatalf("status bar %q lacks %s", line, readmeFile)
	}

	return len([]rune(line[:i]))
}

func TestDragShowsNoHoverOnTheStatusBarPath(t *testing.T) {
	useTrueColor(t)
	m, _ := dragProject(t)
	clickRow(t, m, readmeFile)
	pathX := statusPathX(t, m)
	plain := m.statusBarView()
	pressRow(t, m, notesFile)
	dragTo(m, pathX, m.h-1)

	if m.statusBarView() != plain {
		t.Fatal("dragging over the status bar path should not underline it")
	}

	x, y := outsideExplorer(m)
	releaseAt(m, x, y)
	moveTo(m, pathX, m.h-1)

	if m.statusBarView() == plain {
		t.Fatal("after release, hovering the status bar path should underline it again")
	}
}
