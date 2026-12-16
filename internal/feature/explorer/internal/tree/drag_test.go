package tree_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"tie/internal/feature/explorer/internal/tree"
	"tie/internal/ui/icons"
)

const (
	dragColumn       = 0
	dragJitter       = 2
	emptyTreeRow     = 12
	docsFolder       = "docs"
	draftsFolder     = "drafts"
	srcFolder        = "src"
	guideFile        = "guide.txt"
	mainFile         = "main.go"
	notesFile        = "notes.txt"
	readmeFile       = "readme.md"
	notesText        = "root notes\n"
	clashingNotes    = "docs notes\n"
	guideText        = "guide\n"
	replaceQuestion  = "Replace"
	replaceLabel     = "Replace"
	missingTreeRow   = -1
	sidebarCellLimit = 1
)

func dragProject(t *testing.T) (*tree.Model, string) {
	t.Helper()
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, docsFolder, draftsFolder), 0o755)
	os.MkdirAll(filepath.Join(dir, srcFolder), 0o755)
	os.WriteFile(filepath.Join(dir, docsFolder, guideFile), []byte(guideText), 0o644)
	os.WriteFile(filepath.Join(dir, srcFolder, mainFile), []byte("package main\n"), 0o644)
	os.WriteFile(filepath.Join(dir, notesFile), []byte(notesText), 0o644)
	os.WriteFile(filepath.Join(dir, readmeFile), []byte("readme\n"), 0o644)

	return newExplorer(t, dir), dir
}

// sidebarCell leaves out the indent guides, which only show while the pointer is over the tree.
func sidebarCell(line string) string {
	runes := []rune(strings.ReplaceAll(line, icons.UI().IndentGuide, " "))

	return string(runes[:min(len(runes), treeWidth-sidebarCellLimit)])
}

func rowShows(y int, line, name string) bool {
	return y >= treeTop && slices.Contains(strings.Fields(sidebarCell(line)), name)
}

func treeRowOf(m *tree.Model, name string) int {
	for y, line := range screenLines(m) {
		if rowShows(y, line, name) {
			return y
		}
	}

	return missingTreeRow
}

func lastTreeRowOf(t *testing.T, m *tree.Model, name string) int {
	t.Helper()
	last := missingTreeRow

	for y, line := range screenLines(m) {
		if rowShows(y, line, name) {
			last = y
		}
	}

	if last == missingTreeRow {
		t.Fatalf("%s not shown", name)
	}

	return last
}

func lastTreeRowY() int {
	return treeY(treeHeight - 1)
}

func mustTreeRow(t *testing.T, m *tree.Model, name string) int {
	t.Helper()
	y := treeRowOf(m, name)

	if y == missingTreeRow {
		t.Fatalf("%s not shown in the tree:\n%s", name, strings.Join(screenLines(m), "\n"))
	}

	return y
}

func leadingSpaces(s string) int {
	return len(s) - len(strings.TrimLeft(s, " "))
}

func rowIndent(t *testing.T, m *tree.Model, name string) int {
	t.Helper()

	return leadingSpaces(sidebarCell(screenLines(m)[mustTreeRow(t, m, name)]))
}

func pressRow(t *testing.T, m *tree.Model, name string) tea.Msg {
	t.Helper()

	return m.Update(mouseAt(dragColumn, mustTreeRow(t, m, name), tea.MouseActionPress, tea.MouseButtonLeft))
}

func pressAndLeave(t *testing.T, m *tree.Model, name string) {
	t.Helper()
	pressRow(t, m, name)
	dragAway(m)
}

func dropOverRow(t *testing.T, m *tree.Model, from, over string) tea.Msg {
	t.Helper()
	pressAndLeave(t, m, from)
	y := mustTreeRow(t, m, over)
	dragTo(m, dragColumn+dragJitter, y)

	return releaseAt(m, dragColumn+dragJitter, y)
}

func dragOntoPoint(t *testing.T, m *tree.Model, from string, x, y int) {
	t.Helper()
	pressRow(t, m, from)
	dragTo(m, x, y)
	releaseAt(m, x, y)
}

func clickRow(t *testing.T, m *tree.Model, name string) tea.Msg {
	t.Helper()
	y := mustTreeRow(t, m, name)
	m.Update(mouseAt(dragColumn, y, tea.MouseActionPress, tea.MouseButtonLeft))

	return m.Update(mouseAt(dragColumn, y, tea.MouseActionRelease, tea.MouseButtonNone))
}

func projectFiles(t *testing.T, dir string) []string {
	t.Helper()
	var paths []string
	filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		rel, _ := filepath.Rel(dir, path)
		content, _ := os.ReadFile(path)
		paths = append(paths, rel+":"+string(content))

		return nil
	})

	return paths
}

func fileText(path string) string {
	b, err := os.ReadFile(path)

	if err != nil {
		return "<missing>"
	}

	return string(b)
}

func TestDraggingAFileOntoAnOpenFolderMovesItThere(t *testing.T) {
	m, dir := dragProject(t)
	clickRow(t, m, docsFolder)
	dropOverRow(t, m, notesFile, docsFolder)

	if exists(filepath.Join(dir, notesFile)) || fileText(filepath.Join(dir, docsFolder, notesFile)) != notesText {
		t.Fatalf("notes.txt should move into docs on disk: %v", projectFiles(t, dir))
	}

	if rowIndent(t, m, notesFile) <= rowIndent(t, m, readmeFile) {
		t.Fatalf("the tree should show notes.txt inside docs:\n%s", strings.Join(screenLines(m), "\n"))
	}
}

func TestDraggingAFolderOntoAnOpenFolderMovesItWithItsContents(t *testing.T) {
	m, dir := dragProject(t)
	clickRow(t, m, docsFolder)
	dropOverRow(t, m, srcFolder, docsFolder)

	if exists(filepath.Join(dir, srcFolder)) || !exists(filepath.Join(dir, docsFolder, srcFolder, mainFile)) {
		t.Fatalf("src should move into docs with main.go: %v", projectFiles(t, dir))
	}

	if rowIndent(t, m, srcFolder) <= rowIndent(t, m, docsFolder) {
		t.Fatalf("the tree should show src inside docs:\n%s", strings.Join(screenLines(m), "\n"))
	}
}

func TestDroppingOnAFileMovesIntoThatFilesFolder(t *testing.T) {
	m, dir := dragProject(t)
	clickRow(t, m, docsFolder)
	dropOverRow(t, m, readmeFile, guideFile)

	if exists(filepath.Join(dir, readmeFile)) || !exists(filepath.Join(dir, docsFolder, readmeFile)) {
		t.Fatalf("dropping below guide.txt should move readme.md into docs: %v", projectFiles(t, dir))
	}
}

func TestDroppingOnEmptyTreeSpaceMovesIntoTheProjectRoot(t *testing.T) {
	m, dir := dragProject(t)
	clickRow(t, m, docsFolder)
	dragOntoPoint(t, m, guideFile, dragColumn, treeY(emptyTreeRow))

	if exists(filepath.Join(dir, docsFolder, guideFile)) || fileText(filepath.Join(dir, guideFile)) != guideText {
		t.Fatalf("dropping below the rows should move guide.txt to the root: %v", projectFiles(t, dir))
	}
}

func TestDragMarksTheDropFolderUntilRelease(t *testing.T) {
	useTrueColor(t)
	m, _ := dragProject(t)
	clickRow(t, m, docsFolder)
	clickRow(t, m, notesFile)
	docsY := mustTreeRow(t, m, docsFolder)
	moveTo(m, dragColumn, docsY)
	hovered := treeRowLookUpTo(m, docsY, treeWidth)
	pointerY := mustTreeRow(t, m, docsFolder)
	pressRow(t, m, notesFile)
	dragTo(m, dragColumn+dragJitter, pointerY)

	if marked := treeRowLookUpTo(m, docsY, treeWidth); marked == hovered {
		t.Fatalf("the drop folder should look different from a plain hover: %q", ansi.Strip(marked))
	}

	releaseAt(m, dragColumn+dragJitter, pointerY)
	moveTo(m, dragColumn, docsY)

	if treeRowLookUpTo(m, docsY, treeWidth) != hovered {
		t.Fatal("the drop mark should clear on release, leaving a plain hover")
	}
}

func assertNothingMoved(t *testing.T, dir string, drop func()) {
	t.Helper()
	before := projectFiles(t, dir)
	drop()

	if after := projectFiles(t, dir); !slices.Equal(before, after) {
		t.Fatalf("nothing should move:\nbefore %v\nafter  %v", before, after)
	}
}

func assertNoMessage(t *testing.T, released tea.Msg) {
	t.Helper()

	if released != nil {
		t.Fatalf("a no-op drop should report nothing, got %#v", released)
	}
}

func TestDroppingIntoItsOwnFolderMovesNothing(t *testing.T) {
	m, dir := dragProject(t)
	clickRow(t, m, docsFolder)
	assertNothingMoved(t, dir, func() {
		pressRow(t, m, draftsFolder)
		y := mustTreeRow(t, m, docsFolder)
		dragTo(m, dragColumn+dragJitter, y)
		assertNoMessage(t, releaseAt(m, dragColumn+dragJitter, y))
	})
}

func TestDroppingAFolderIntoItselfMovesNothing(t *testing.T) {
	m, dir := dragProject(t)
	clickRow(t, m, srcFolder)
	assertNothingMoved(t, dir, func() {
		pressRow(t, m, srcFolder)
		y := mustTreeRow(t, m, srcFolder)
		dragTo(m, dragColumn+dragJitter, y)
		assertNoMessage(t, releaseAt(m, dragColumn+dragJitter, y))
	})
}

func TestDroppingAFolderIntoItsOwnSubfolderMovesNothing(t *testing.T) {
	m, dir := dragProject(t)
	clickRow(t, m, docsFolder)
	clickRow(t, m, draftsFolder)
	assertNothingMoved(t, dir, func() {
		pressRow(t, m, docsFolder)
		y := mustTreeRow(t, m, draftsFolder)
		dragTo(m, dragColumn+dragJitter, y)
		assertNoMessage(t, releaseAt(m, dragColumn+dragJitter, y))
	})
}

func TestReleasingOutsideTheExplorerMovesNothing(t *testing.T) {
	m, dir := dragProject(t)
	assertNothingMoved(t, dir, func() {
		pressRow(t, m, notesFile)
		dragAway(m)
		assertNoMessage(t, releaseAway(m))
	})
}

func clashingProject(t *testing.T) (*tree.Model, string) {
	t.Helper()
	m, dir := dragProject(t)
	os.WriteFile(filepath.Join(dir, docsFolder, notesFile), []byte(clashingNotes), 0o644)
	m.Update(tree.Refresh{})

	return m, dir
}

func dropRootNotesIntoDocs(t *testing.T, m *tree.Model) tea.Msg {
	t.Helper()
	clickRow(t, m, docsFolder)
	m.Update(mouseAt(dragColumn, lastTreeRowOf(t, m, notesFile), tea.MouseActionPress, tea.MouseButtonLeft))
	y := mustTreeRow(t, m, docsFolder)
	dragTo(m, dragColumn+dragJitter, y)

	return releaseAt(m, dragColumn+dragJitter, y)
}

func TestNameClashConfirmedReplacesTheTargetItem(t *testing.T) {
	m, dir := clashingProject(t)
	asked := dropRootNotesIntoDocs(t, m)

	if fileText(filepath.Join(dir, notesFile)) != notesText || fileText(filepath.Join(dir, docsFolder, notesFile)) != clashingNotes {
		t.Fatalf("a name clash must ask before touching either file: %v", projectFiles(t, dir))
	}

	question, isConfirm := asked.(tree.Confirm)

	if !isConfirm || !strings.Contains(question.Question, replaceQuestion) {
		t.Fatalf("a dialog should ask to replace, got %#v", asked)
	}

	choose(t, m, question.Items, replaceLabel, "")

	if exists(filepath.Join(dir, notesFile)) || fileText(filepath.Join(dir, docsFolder, notesFile)) != notesText {
		t.Fatalf("confirming should replace docs/notes.txt with the dragged one: %v", projectFiles(t, dir))
	}
}

func TestPlainClickInTheExplorerStillOpensAndExpands(t *testing.T) {
	m, dir := dragProject(t)
	assertNothingMoved(t, dir, func() {
		opened := clickRow(t, m, notesFile)

		if open, ok := opened.(tree.OpenFile); !ok || open.Path != filepath.Join(dir, notesFile) {
			t.Fatalf("a click should open notes.txt, got %#v", opened)
		}

		clickRow(t, m, docsFolder)
		mustTreeRow(t, m, guideFile)
	})
}

func treeRowLookUpTo(m *tree.Model, y, width int) string {
	return trailingStyles.ReplaceAllString(ansi.Truncate(styledLine(m, y), width, ""), "")
}

func treeRowLook(m *tree.Model, y int) string {
	return treeRowLookUpTo(m, y, treeWidth-sidebarCellLimit)
}

var trailingStyles = regexp.MustCompile(`(\x1b\[[0-9;]*m)+$`)

func TestFolderTogglesOnReleaseNotOnPress(t *testing.T) {
	m, _ := dragProject(t)
	pressRow(t, m, docsFolder)

	if treeRowOf(m, guideFile) != missingTreeRow {
		t.Fatalf("pressing docs alone should not expand it:\n%s", strings.Join(screenLines(m), "\n"))
	}

	releaseAt(m, dragColumn, mustTreeRow(t, m, docsFolder))
	mustTreeRow(t, m, guideFile)
}

func TestFileOpensOnReleaseOnTheSameRowNotOnPress(t *testing.T) {
	m, dir := dragProject(t)

	if pressed := pressRow(t, m, notesFile); pressed != nil {
		t.Fatalf("pressing notes.txt alone should not open it, got %#v", pressed)
	}

	y := mustTreeRow(t, m, notesFile)
	dragTo(m, dragColumn+dragJitter, y)
	released := releaseAt(m, dragColumn+dragJitter, y)

	if open, ok := released.(tree.OpenFile); !ok || open.Path != filepath.Join(dir, notesFile) {
		t.Fatalf("releasing on the pressed row should open notes.txt, got %#v", released)
	}
}

func TestDraggingAnExpandedFolderKeepsItExpanded(t *testing.T) {
	m, _ := dragProject(t)
	clickRow(t, m, docsFolder)
	srcY := mustTreeRow(t, m, srcFolder)
	pressRow(t, m, docsFolder)
	dragTo(m, dragColumn+dragJitter, srcY)
	dragOutsideAndRelease(m)
	mustTreeRow(t, m, guideFile)
}

func TestDraggingAFileIntoAFolderDoesNotOpenIt(t *testing.T) {
	m, _ := dragProject(t)
	clickRow(t, m, docsFolder)
	dropped := dropOverRow(t, m, notesFile, docsFolder)

	if _, opened := dropped.(tree.OpenFile); opened {
		t.Fatalf("dragging notes.txt should not open it, got %#v", dropped)
	}
}

func TestDragHidesTheSelectionOnOtherRowsUntilRelease(t *testing.T) {
	useTrueColor(t)
	m, _ := dragProject(t)
	readmeY := mustTreeRow(t, m, readmeFile)
	plain := treeRowLook(m, readmeY)
	clickRow(t, m, readmeFile)
	moveAway(m)
	selected := treeRowLook(m, readmeY)
	pressRow(t, m, notesFile)
	dragTo(m, dragColumn+dragJitter, treeY(emptyTreeRow))

	if treeRowLook(m, mustTreeRow(t, m, readmeFile)) != plain {
		t.Fatal("while dragging, the selected readme.md row should not be highlighted")
	}

	dragOutsideAndRelease(m)

	if treeRowLook(m, readmeY) != selected {
		t.Fatal("after release readme.md should show its selection again")
	}
}
