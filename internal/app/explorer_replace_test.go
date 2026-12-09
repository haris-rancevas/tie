package app

import (
	"path/filepath"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func tabsOn(m *Model, path string) int {
	count := 0

	for _, e := range m.tabs.Editors {
		if e.Path == path {
			count++
		}
	}

	return count
}

func TestReplacingAnOpenFileLeavesOneTabWithTheMovedContent(t *testing.T) {
	m, dir := clashingProject(t)
	clickRow(t, m, docsFolder)
	clickRow(t, m, notesFile)
	clickRow(t, m, notesFile)
	replaced := filepath.Join(dir, docsFolder, notesFile)

	if tabsOn(m, replaced) != 1 {
		t.Fatalf("setup: docs/notes.txt should be open once, tabs %d", len(m.tabs.Editors))
	}

	rootNotes := lastTreeRowOf(t, m, notesFile)
	pointerY := mustTreeRow(t, m, docsFolder)
	m.Update(mouseAt(dragColumn, rootNotes, tea.MouseActionPress, tea.MouseButtonLeft))
	releaseAt(m, dragColumn, rootNotes)
	m.Update(mouseAt(dragColumn, rootNotes, tea.MouseActionPress, tea.MouseButtonLeft))
	dragTo(m, dragColumn+dragJitter, pointerY)
	releaseAt(m, dragColumn+dragJitter, pointerY)
	m.Update(key(tea.KeyEnter))

	if got := tabsOn(m, replaced); got != 1 {
		t.Fatalf("two editors share %s", replaced)
	}

	tab, _ := m.tabs.Find(replaced)

	if shown := m.tabs.Editors[tab].Buf.String(); shown != notesText {
		t.Fatalf("the tab should show the moved file, got %q", shown)
	}
}
