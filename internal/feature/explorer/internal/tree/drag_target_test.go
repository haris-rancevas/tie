package tree_test

import (
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/feature/explorer/internal/tree"
)

func styledLine(m *tree.Model, y int) string {
	lines := strings.Split(m.View(true), "\n")

	if y >= len(lines) {
		return ""
	}

	return lines[y]
}

func screen(m *tree.Model) string {
	return strings.Join(screenLines(m), "\n")
}

func assertMovedTo(t *testing.T, dir, from, to string) {
	t.Helper()

	if exists(from) || !exists(to) {
		t.Fatalf("%s should move to %s: %v", from, to, projectFiles(t, dir))
	}
}

func dropOnto(m *tree.Model, y int) {
	dragTo(m, treePointerColumn, y)
	releaseAt(m, treePointerColumn, y)
}

func TestDragOverAnOpenFolderRowDropsIntoIt(t *testing.T) {
	m, dir := dragProject(t)
	clickRow(t, m, docsFolder)
	docsY := mustTreeRow(t, m, docsFolder)
	pressRow(t, m, notesFile)
	dropOnto(m, docsY)
	assertMovedTo(t, dir, filepath.Join(dir, notesFile), filepath.Join(dir, docsFolder, notesFile))
}

func TestDragOverAClosedFolderRowDropsIntoItWithoutOpeningIt(t *testing.T) {
	m, dir := dragProject(t)
	clickRow(t, m, docsFolder)
	pressAndLeave(t, m, guideFile)
	srcY := mustTreeRow(t, m, srcFolder)
	dragTo(m, treePointerColumn, srcY)

	if treeRowOf(m, mainFile) != missingTreeRow {
		t.Fatalf("src should stay closed while hovered:\n%s", screen(m))
	}

	releaseAt(m, treePointerColumn, srcY)
	assertMovedTo(t, dir, filepath.Join(dir, docsFolder, guideFile), filepath.Join(dir, srcFolder, guideFile))

	if treeRowOf(m, mainFile) != missingTreeRow {
		t.Fatalf("src should stay closed after the drop:\n%s", screen(m))
	}
}

func TestDragOverAFileRowDropsIntoThatFilesFolder(t *testing.T) {
	m, dir := dragProject(t)
	clickRow(t, m, docsFolder)
	guideY := mustTreeRow(t, m, guideFile)
	pressRow(t, m, readmeFile)
	dropOnto(m, guideY)
	assertMovedTo(t, dir, filepath.Join(dir, readmeFile), filepath.Join(dir, docsFolder, readmeFile))
}

func TestDragOverTheProjectHeaderDropsIntoTheRoot(t *testing.T) {
	m, dir := dragProject(t)
	clickRow(t, m, docsFolder)
	pressRow(t, m, guideFile)
	dropOnto(m, projectHeaderY)
	assertMovedTo(t, dir, filepath.Join(dir, docsFolder, guideFile), filepath.Join(dir, guideFile))
}

func TestDragOverEmptySpaceBelowTheTreeDropsIntoTheRoot(t *testing.T) {
	m, dir := dragProject(t)
	clickRow(t, m, docsFolder)
	pressRow(t, m, guideFile)
	dropOnto(m, treeY(emptyTreeRow))
	assertMovedTo(t, dir, filepath.Join(dir, docsFolder, guideFile), filepath.Join(dir, guideFile))
}

func TestDragOutsideTheExplorerLeavesTheRowsAsTheyWere(t *testing.T) {
	m, _ := dragProject(t)
	pressAndLeave(t, m, notesFile)
	before := treeTexts(m)
	dragTo(m, treePointerColumn, mustTreeRow(t, m, docsFolder))
	dragAway(m)
	assertTreeRowsUnchanged(t, m, before)
}

func TestDragRowsLookAsBeforeAfterRelease(t *testing.T) {
	m, _ := dragProject(t)
	before := treeTexts(m)
	pressRow(t, m, readmeFile)
	dropOnto(m, treeY(emptyTreeRow))
	assertTreeRowsUnchanged(t, m, before)
}

func TestDragRowsLookAsBeforeAfterAnAbandonedDrag(t *testing.T) {
	m, _ := dragProject(t)
	before := treeTexts(m)
	docsY := mustTreeRow(t, m, docsFolder)
	pressRow(t, m, readmeFile)
	dragTo(m, treePointerColumn, docsY)
	moveTo(m, treePointerColumn, docsY)
	assertTreeRowsUnchanged(t, m, before)
}

const (
	visibleTreeRows  = 3
	lastVisibleTreeY = treeTop + visibleTreeRows - 1
)

func scrolledDuringDrag(t *testing.T) (*tree.Model, string) {
	t.Helper()
	m, dir := dragProject(t)
	clickRow(t, m, srcFolder)
	m.SetSize(treeWidth, visibleTreeRows)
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

func dragTo(m *tree.Model, x, y int) {
	m.Update(mouseAt(x, y, tea.MouseActionMotion, tea.MouseButtonLeft))
}

func moveTo(m *tree.Model, x, y int) {
	m.Update(mouseAt(x, y, tea.MouseActionMotion, tea.MouseButtonNone))
}

func releaseAt(m *tree.Model, x, y int) tea.Msg {
	return m.Update(mouseAt(x, y, tea.MouseActionRelease, tea.MouseButtonNone))
}

func dragAway(m *tree.Model) {
	m.Update(tree.Away(mouseAt(0, 0, tea.MouseActionMotion, tea.MouseButtonLeft)))
}

func moveAway(m *tree.Model) {
	m.Update(tree.Away(mouseAt(0, 0, tea.MouseActionMotion, tea.MouseButtonNone)))
}

func releaseAway(m *tree.Model) tea.Msg {
	return m.Update(tree.Away(mouseAt(0, 0, tea.MouseActionRelease, tea.MouseButtonNone)))
}

func dragOutsideAndRelease(m *tree.Model) {
	dragAway(m)
	releaseAway(m)
}
