package routing_test

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/app/internal/routing"
	"tie/internal/app/internal/testkit"
)

const (
	menuTitleX = 2
	// The tab bar scrolls a lone tab's close button out of view at the usual test width.
	wideEnoughForTheCloseButton = 120
)

func TestDragShowsNoHoverOnATabOrItsCloseMark(t *testing.T) {
	testkit.UseTrueColor(t)
	m, _ := dragProject(t)
	m.Update(tea.WindowSizeMsg{Width: wideEnoughForTheCloseButton, Height: 20})
	clickRow(t, m, readmeFile)
	plain := m.Docs.Tabs.View()
	pressRow(t, m, notesFile)
	dragTo(m, testkit.TabCenter(t, m, 0), testkit.TabBarY)

	if m.Docs.Tabs.View() != plain {
		t.Fatal("dragging over the readme.md tab should not hover it or its close mark")
	}

	x, y := outsideExplorer(m)
	releaseAt(m, x, y)
	moveTo(m, testkit.TabCenter(t, m, 0), testkit.TabBarY)

	if m.Docs.Tabs.View() == plain {
		t.Fatal("after release, hovering the tab should highlight it again")
	}
}

func TestDragShowsNoHoverOnAMenuTitle(t *testing.T) {
	testkit.UseTrueColor(t)
	m, _ := dragProject(t)
	plain := m.MenuBarView()
	pressRow(t, m, notesFile)
	dragTo(m, menuTitleX, 0)

	if m.MenuBarView() != plain {
		t.Fatal("dragging over a menu title should not highlight it")
	}

	x, y := outsideExplorer(m)
	releaseAt(m, x, y)
	moveTo(m, menuTitleX, 0)

	if m.MenuBarView() == plain {
		t.Fatal("after release, hovering a menu title should highlight it again")
	}
}

func statusPathX(t *testing.T, m *routing.Model) int {
	t.Helper()
	line := testkit.StatusLine(m)
	i := strings.Index(line, readmeFile)

	if i < 0 {
		t.Fatalf("status bar %q lacks %s", line, readmeFile)
	}

	return len([]rune(line[:i]))
}

func TestDragShowsNoHoverOnTheStatusBarPath(t *testing.T) {
	testkit.UseTrueColor(t)
	m, _ := dragProject(t)
	clickRow(t, m, readmeFile)
	pathX := statusPathX(t, m)
	plain := m.FooterView()
	pressRow(t, m, notesFile)
	dragTo(m, pathX, m.H-1)

	if m.FooterView() != plain {
		t.Fatal("dragging over the status bar path should not underline it")
	}

	x, y := outsideExplorer(m)
	releaseAt(m, x, y)
	moveTo(m, pathX, m.H-1)

	if m.FooterView() == plain {
		t.Fatal("after release, hovering the status bar path should underline it again")
	}
}
