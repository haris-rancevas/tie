package app

import (
	"path/filepath"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

const (
	visibleTreeRows  = 3
	lastVisibleTreeY = treeTop + visibleTreeRows - 1
)

func scrolledDuringDrag(t *testing.T) (*Model, string) {
	t.Helper()
	m, dir := dragProject(t)
	clickRow(t, m, srcFolder)
	m.Update(tea.WindowSizeMsg{Width: 80, Height: treeTop + footerGap + 1 + visibleTreeRows})
	pressRow(t, m, docsFolder)
	dragTo(m, treePointerColumn, lastVisibleTreeY)
	m.Update(mouseAt(dragColumn, lastVisibleTreeY, tea.MouseActionPress, tea.MouseButtonWheelDown))

	return m, dir
}

func TestDragDropFollowsTheFolderScrolledUnderThePointer(t *testing.T) {
	m, dir := scrolledDuringDrag(t)
	dragTo(m, treePointerColumn, treeTop)
	releaseAt(m, treePointerColumn, treeTop)

	if exists(filepath.Join(dir, docsFolder)) || !exists(filepath.Join(dir, srcFolder, docsFolder, guideFile)) {
		t.Fatalf("after scrolling, docs should drop into src, the folder of main.go above the pointer: %v", projectFiles(t, dir))
	}
}
