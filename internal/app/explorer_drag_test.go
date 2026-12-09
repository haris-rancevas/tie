package app

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"

	"tie/config"
	"tie/internal/feature/explorer"
)

const (
	dragColumn       = 3
	dragJitter       = 2
	editorColumnGap  = 5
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
	unsavedEdit      = "!"
	replaceQuestion  = "Replace"
	missingTreeRow   = -1
	sidebarCellLimit = 1
)

const (
	grabbingPointer    = "grabbing"
	noDropPointer      = "no-drop"
	grabbingX11Pointer = "fleur"
	noDropX11Pointer   = "crossed_circle"
)

func dragProject(t *testing.T) (*Model, string) {
	t.Helper()
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, docsFolder, draftsFolder), 0o755)
	os.MkdirAll(filepath.Join(dir, srcFolder), 0o755)
	os.WriteFile(filepath.Join(dir, docsFolder, guideFile), []byte(guideText), 0o644)
	os.WriteFile(filepath.Join(dir, srcFolder, mainFile), []byte("package main\n"), 0o644)
	os.WriteFile(filepath.Join(dir, notesFile), []byte(notesText), 0o644)
	os.WriteFile(filepath.Join(dir, readmeFile), []byte("readme\n"), 0o644)
	m := New(dir, &fakeClip{}, config.Default())
	t.Cleanup(m.Close)
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 20})

	return m, dir
}

func sidebarCell(m *Model, line string) string {
	runes := []rune(line)

	return string(runes[:min(len(runes), m.sidebarWidth()-sidebarCellLimit)])
}

func rowShows(m *Model, y int, line, name string) bool {
	return y >= treeTop && slices.Contains(strings.Fields(sidebarCell(m, line)), name)
}

func treeRowOf(m *Model, name string) int {
	for y, line := range screenLines(m) {
		if rowShows(m, y, line, name) {
			return y
		}
	}

	return missingTreeRow
}

func lastTreeRowOf(t *testing.T, m *Model, name string) int {
	t.Helper()
	last := missingTreeRow

	for y, line := range screenLines(m) {
		if rowShows(m, y, line, name) {
			last = y
		}
	}

	if last == missingTreeRow {
		t.Fatalf("%s not shown", name)
	}

	return last
}

func mustTreeRow(t *testing.T, m *Model, name string) int {
	t.Helper()
	y := treeRowOf(m, name)

	if y == missingTreeRow {
		t.Fatalf("%s not shown in the tree:\n%s", name, strings.Join(screenLines(m), "\n"))
	}

	return y
}

func pressRow(t *testing.T, m *Model, name string) {
	t.Helper()
	m.Update(mouseAt(dragColumn, mustTreeRow(t, m, name), tea.MouseActionPress, tea.MouseButtonLeft))
}

func pressAndLeave(t *testing.T, m *Model, name string) {
	t.Helper()
	pressRow(t, m, name)
	x, y := outsideExplorer(m)
	dragTo(m, x, y)
}

func dropOverRow(t *testing.T, m *Model, from, over string) {
	t.Helper()
	pressAndLeave(t, m, from)
	y := mustTreeRow(t, m, over)
	dragTo(m, dragColumn+dragJitter, y)
	releaseAt(m, dragColumn+dragJitter, y)
}

func clickRow(t *testing.T, m *Model, name string) {
	t.Helper()
	y := mustTreeRow(t, m, name)
	m.Update(mouseAt(dragColumn, y, tea.MouseActionPress, tea.MouseButtonLeft))
	m.Update(mouseAt(dragColumn, y, tea.MouseActionRelease, tea.MouseButtonNone))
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

func clashingProject(t *testing.T) (*Model, string) {
	t.Helper()
	m, dir := dragProject(t)
	os.WriteFile(filepath.Join(dir, docsFolder, notesFile), []byte(clashingNotes), 0o644)
	m.tree.Update(explorer.Refresh{})

	return m, dir
}

func dropRootNotesIntoDocs(t *testing.T, m *Model) {
	t.Helper()
	clickRow(t, m, docsFolder)
	m.Update(mouseAt(dragColumn, lastTreeRowOf(t, m, notesFile), tea.MouseActionPress, tea.MouseButtonLeft))
	y := mustTreeRow(t, m, docsFolder)
	dragTo(m, dragColumn+dragJitter, y)
	releaseAt(m, dragColumn+dragJitter, y)
}

func dropNotesOnDocsAndExpectQuestion(t *testing.T, m *Model, dir string) {
	t.Helper()
	dropRootNotesIntoDocs(t, m)

	if fileText(filepath.Join(dir, notesFile)) != notesText || fileText(filepath.Join(dir, docsFolder, notesFile)) != clashingNotes {
		t.Fatalf("a name clash must ask before touching either file: %v", projectFiles(t, dir))
	}

	if !strings.Contains(ansi.Strip(m.View()), replaceQuestion) {
		t.Fatalf("a dialog should ask to replace:\n%s", strings.Join(screenLines(m), "\n"))
	}
}

func editOpenFile(t *testing.T, m *Model, name string) {
	t.Helper()
	clickRow(t, m, name)
	clickRow(t, m, name)
	x, y := textCell(m, 0, 0)
	m.Update(click(x, y))
	m.Update(key(tea.KeyRunes, []rune(unsavedEdit)...))
}

func saveActiveTab(m *Model) {
	x, y := textCell(m, 0, 0)
	m.Update(click(x, y))
	m.Update(key(tea.KeyCtrlS))
}

func assertPointer(t *testing.T, m *Model, want string) {
	t.Helper()

	if !strings.HasSuffix(m.View(), ansi.SetPointerShape(want)) {
		t.Fatalf("the pointer should be %q", want)
	}
}

func outsideExplorer(m *Model) (int, int) {
	return m.editorX() + editorColumnGap, editorY(0)
}

func TestOpenTabFollowsAMovedFileAndKeepsItsEdits(t *testing.T) {
	m, dir := dragProject(t)
	editOpenFile(t, m, notesFile)
	clickRow(t, m, docsFolder)
	dropOverRow(t, m, notesFile, docsFolder)
	saveActiveTab(m)

	if got := fileText(filepath.Join(dir, docsFolder, notesFile)); got != unsavedEdit+notesText {
		t.Fatalf("saving should write the kept edit to the new path, got %q", got)
	}

	if exists(filepath.Join(dir, notesFile)) {
		t.Fatal("saving must not recreate the file at its old path")
	}
}

func TestOpenTabInsideAMovedFolderFollowsItAndKeepsItsEdits(t *testing.T) {
	m, dir := dragProject(t)
	clickRow(t, m, docsFolder)
	editOpenFile(t, m, guideFile)
	clickRow(t, m, srcFolder)
	dropOverRow(t, m, docsFolder, srcFolder)
	saveActiveTab(m)

	if got := fileText(filepath.Join(dir, srcFolder, docsFolder, guideFile)); got != unsavedEdit+guideText {
		t.Fatalf("saving should write the kept edit inside the moved folder, got %q", got)
	}

	if exists(filepath.Join(dir, docsFolder)) {
		t.Fatal("saving must not recreate the old folder")
	}
}

func TestNameClashCancelledLeavesBothItems(t *testing.T) {
	m, dir := clashingProject(t)
	dropNotesOnDocsAndExpectQuestion(t, m, dir)
	m.Update(key(tea.KeyEsc))

	if fileText(filepath.Join(dir, notesFile)) != notesText || fileText(filepath.Join(dir, docsFolder, notesFile)) != clashingNotes {
		t.Fatalf("cancelling should leave both files as they were: %v", projectFiles(t, dir))
	}

	if strings.Contains(ansi.Strip(m.View()), replaceQuestion) {
		t.Fatal("cancelling should close the dialog")
	}
}

func TestDragShowsTheGrabbingPointerOverAValidFolderUntilRelease(t *testing.T) {
	m, _ := dragProject(t)
	clickRow(t, m, docsFolder)
	pressRow(t, m, notesFile)
	y := mustTreeRow(t, m, docsFolder)
	dragTo(m, dragColumn+dragJitter, y)
	assertPointer(t, m, grabbingPointer)
	releaseAt(m, dragColumn+dragJitter, y)
	assertPointer(t, m, pointerHand)
}

func TestDragOverItsOwnFolderShowsTheNoDropPointer(t *testing.T) {
	m, _ := dragProject(t)
	clickRow(t, m, docsFolder)
	pressRow(t, m, draftsFolder)
	dragTo(m, dragColumn+dragJitter, mustTreeRow(t, m, docsFolder))
	assertPointer(t, m, noDropPointer)
}

func TestDragBackOntoItselfShowsTheNoDropPointer(t *testing.T) {
	m, _ := dragProject(t)
	srcY := mustTreeRow(t, m, srcFolder)
	pressRow(t, m, srcFolder)
	dragTo(m, dragColumn+dragJitter, mustTreeRow(t, m, readmeFile))
	dragTo(m, dragColumn+dragJitter, srcY)
	assertPointer(t, m, noDropPointer)
}

func TestDragOverItsOwnSubfolderShowsTheNoDropPointer(t *testing.T) {
	m, _ := dragProject(t)
	clickRow(t, m, docsFolder)
	clickRow(t, m, draftsFolder)
	pressRow(t, m, docsFolder)
	dragTo(m, dragColumn+dragJitter, mustTreeRow(t, m, draftsFolder))
	assertPointer(t, m, noDropPointer)
}

func TestDragOutsideTheExplorerShowsTheNoDropPointerUntilRelease(t *testing.T) {
	m, _ := dragProject(t)
	pressRow(t, m, notesFile)
	x, y := outsideExplorer(m)
	dragTo(m, x, y)
	assertPointer(t, m, noDropPointer)
	releaseAt(m, x, y)
	released := m.View()
	m.Update(mouseAt(x, y, tea.MouseActionMotion, tea.MouseButtonNone))

	if !strings.HasSuffix(released, ansi.SetPointerShape(m.pointerName())) {
		t.Fatal("after release the pointer should follow the usual rules")
	}
}

func TestITermIsAskedForDragPointersByTheX11NamesItKnows(t *testing.T) {
	m, _ := dragProject(t)
	m.UseX11PointerNames()
	clickRow(t, m, docsFolder)
	pressRow(t, m, notesFile)
	dragTo(m, dragColumn+dragJitter, mustTreeRow(t, m, docsFolder))
	assertPointer(t, m, grabbingX11Pointer)
	x, y := outsideExplorer(m)
	dragTo(m, x, y)
	assertPointer(t, m, noDropX11Pointer)
}

func useTrueColor(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(termenv.Ascii) })
}
