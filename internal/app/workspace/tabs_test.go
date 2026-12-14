package workspace_test

import (
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"tie/internal/app/internal/routing"
	"tie/internal/app/internal/testkit"
	"tie/internal/ui/icons"
)

func TestSingleClicksInTheTreeShareOnePreviewTab(t *testing.T) {
	m, _, _ := testkit.Setup(t)
	testkit.ClickTree(m, 0)
	testkit.ClickTree(m, 1)

	if len(m.Docs.Tabs.Documents()) != 1 || !m.Docs.Tabs.IsPreview(0) || filepath.Base(m.Docs.Current().Path) != "b.txt" {
		t.Fatalf("tabs %s, preview %v", tabNames(m), m.Docs.Tabs.IsPreview(0))
	}

	m.View()

	if !strings.Contains(testkit.ScreenLines(m)[0], icons.UI().PreviewTab) {
		t.Fatal("the preview tab shows its icon")
	}
}

func TestDoubleClickingAPreviewTabKeepsIt(t *testing.T) {
	m, _, _ := testkit.Setup(t)
	testkit.ClickTree(m, 0)
	m.View()
	m.Update(testkit.Click(testkit.TabCenter(t, m, 0), testkit.TabBarY))
	m.Update(testkit.Click(testkit.TabCenter(t, m, 0), testkit.TabBarY))
	testkit.ClickTree(m, 1)

	if len(m.Docs.Tabs.Documents()) != 2 {
		t.Fatalf("double-clicking the tab should keep it: %s", tabNames(m))
	}
}

func TestTypingKeepsThePreviewTab(t *testing.T) {
	m, _, _ := testkit.Setup(t)
	testkit.ClickTree(m, 0)
	m.Update(testkit.Click(testkit.TextCell(m, 0, 0)))
	m.Update(testkit.Key(tea.KeyRunes, 'x'))
	testkit.ClickTree(m, 1)

	if len(m.Docs.Tabs.Documents()) != 2 || m.Docs.Tabs.IsPreview(0) {
		t.Fatalf("an edited preview should become a normal tab: %s", tabNames(m))
	}
}

func tabNames(m *routing.Model) string {
	var names []string

	for _, e := range m.Docs.Tabs.Documents() {
		names = append(names, filepath.Base(e.Path))
	}

	return strings.Join(names, ",")
}

func TestDraggingATabReordersTabs(t *testing.T) {
	m := testkit.OpenTwoTabs(t)
	m.Update(testkit.MouseAt(testkit.TabCenter(t, m, 0), testkit.TabBarY, tea.MouseActionPress, tea.MouseButtonLeft))
	m.Update(testkit.MouseAt(testkit.TabCenter(t, m, 1), testkit.TabBarY, tea.MouseActionMotion, tea.MouseButtonLeft))
	m.Update(testkit.MouseAt(testkit.TabCenter(t, m, 1), testkit.TabBarY, tea.MouseActionRelease, tea.MouseButtonNone))

	if got := tabNames(m); got != "b.txt,a.txt" {
		t.Fatalf("order %s", got)
	}

	if filepath.Base(m.Docs.Current().Path) != "a.txt" {
		t.Fatal("the dragged tab should stay active")
	}
}

func TestMiddleClickClosesTab(t *testing.T) {
	m := testkit.OpenTwoTabs(t)
	m.Update(testkit.MouseAt(testkit.TabCenter(t, m, 0), testkit.TabBarY, tea.MouseActionPress, tea.MouseButtonMiddle))

	if tabNames(m) != "b.txt" {
		t.Fatalf("tabs %s", tabNames(m))
	}
}

func TestUnsavedTabShowsStarAndKeepsCloseButton(t *testing.T) {
	m := testkit.OpenA(t)
	m.Update(testkit.Key(tea.KeyRunes, 'x'))
	label := ansi.Strip(m.Docs.Tabs.View())

	if !strings.Contains(label, "a.txt*") || !strings.Contains(label, icons.UI().TabClose) {
		t.Fatalf("label %q", label)
	}

	if !strings.Contains(ansi.Strip(m.View()), "a.txt*") {
		t.Fatal("status bar should mark the unsaved file too")
	}
}
