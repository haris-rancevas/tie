package app

import (
	"path/filepath"
	"testing"

	"tie/internal/core/git"
	"tie/internal/feature/editor"
)

const originProblems = 2

func markedNotes(t *testing.T) *Model {
	t.Helper()
	useTrueColor(t)
	m, dir := dragProject(t)
	notes := filepath.Join(dir, notesFile)
	m.tree.SetProblems(map[string]editor.ProblemCount{notes: {Errors: originProblems}})
	m.tree.SetGitStatuses(map[string]git.FileStatus{notes: git.Modified})

	return m
}

func treeRowsNamed(m *Model, name string) []int {
	var rows []int

	for y := treeTop; y <= lastTreeRowY(m); y++ {
		if rowShows(m, y, screenLines(m)[y], name) {
			rows = append(rows, y)
		}
	}

	return rows
}

func TestDragShowsTheDraggedRowOnlyAsTheImageOnceThePointerLeavesIt(t *testing.T) {
	useTrueColor(t)
	m := docsOpened(t)
	docsY := mustTreeRow(t, m, docsFolder)
	dragOver(t, m, notesFile, docsY)
	rows := treeRowsNamed(m, notesFile)

	if len(rows) != 1 || rows[0] != docsY+imageBelowPointer {
		t.Fatalf("notes.txt should appear once, as the drag image on line %d, found %v:\n%s", docsY+imageBelowPointer, rows, screen(m))
	}
}

func TestDragOfAFolderHidesItsVisibleChildren(t *testing.T) {
	m := docsOpened(t)
	dragOver(t, m, docsFolder, treeY(emptyTreeRow))

	if treeRowOf(m, draftsFolder) != missingTreeRow || treeRowOf(m, guideFile) != missingTreeRow || len(treeRowsNamed(m, docsFolder)) != 1 {
		t.Fatalf("docs and its contents should be gone from the tree, docs shown only as the drag image:\n%s", screen(m))
	}
}

func TestDragRowsBelowTheDraggedRowCloseTheGap(t *testing.T) {
	m := docsOpened(t)
	draftsY := mustTreeRow(t, m, draftsFolder)
	guide := rowText(m, mustTreeRow(t, m, guideFile))
	dragOver(t, m, draftsFolder, treeY(emptyTreeRow))

	if rowText(m, draftsY) != guide {
		t.Fatalf("guide.txt should move up into the line drafts left:\n%s", screen(m))
	}
}

func TestDragPressWithoutLeavingTheRowKeepsTheNormalTree(t *testing.T) {
	m := docsOpened(t)
	before := treeTexts(m)
	notesY := mustTreeRow(t, m, notesFile)
	dragOver(t, m, notesFile, notesY)
	assertTreeRowsUnchanged(t, m, before)
}

func TestDragTargetsTheRowShownUnderThePointerWithTheDraggedRowGone(t *testing.T) {
	m, dir := dragProject(t)
	clickRow(t, m, docsFolder)
	guideY := mustTreeRow(t, m, guideFile)
	pressRow(t, m, guideFile)
	dragTo(m, treePointerColumn, treeY(emptyTreeRow))
	dropOnto(m, guideY)
	assertMovedTo(t, dir, filepath.Join(dir, docsFolder, guideFile), filepath.Join(dir, srcFolder, guideFile))
}

func TestDragOriginalRowLooksNormalAgainAfterDroppingWhereItStays(t *testing.T) {
	m := markedNotes(t)
	notesY := mustTreeRow(t, m, notesFile)
	before := treeRowLook(m, notesY)
	pressRow(t, m, notesFile)
	dropOnto(m, treeY(emptyTreeRow))

	if after := treeRowLook(m, notesY); after != before {
		t.Fatalf("notes.txt should look as before after the drop:\nbefore %q\nnow    %q", before, after)
	}
}

func TestDragOriginalRowLooksNormalAgainAfterReleasingOutsideTheExplorer(t *testing.T) {
	m := markedNotes(t)
	notesY := mustTreeRow(t, m, notesFile)
	before := treeRowLook(m, notesY)
	pressRow(t, m, notesFile)
	dragOutsideAndRelease(m)

	if after := treeRowLook(m, notesY); after != before {
		t.Fatalf("notes.txt should look as before after the drag ends:\nbefore %q\nnow    %q", before, after)
	}
}
