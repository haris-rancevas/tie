package app

import (
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

const projectHeaderY = bodyTop

func styledLine(m *Model, y int) string {
	return strings.Split(m.View(), "\n")[y]
}

func screen(m *Model) string {
	return strings.Join(screenLines(m), "\n")
}

func assertMovedTo(t *testing.T, dir, from, to string) {
	t.Helper()

	if exists(from) || !exists(to) {
		t.Fatalf("%s should move to %s: %v", from, to, projectFiles(t, dir))
	}
}

func dropOnto(m *Model, y int) {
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
	x, y := outsideExplorer(m)
	dragTo(m, x, y)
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
	m.Update(mouseAt(treePointerColumn, docsY, tea.MouseActionMotion, tea.MouseButtonNone))
	assertTreeRowsUnchanged(t, m, before)
}
