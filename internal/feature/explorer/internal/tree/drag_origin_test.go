package tree_test

import (
	"path/filepath"
	"strings"
	"testing"

	"tie/internal/core/git"
	"tie/internal/feature/explorer/internal/tree"
)

const originProblems = 2

func markedNotes(t *testing.T) *tree.Model {
	t.Helper()
	useTrueColor(t)
	m, dir := dragProject(t)
	notes := filepath.Join(dir, notesFile)
	m.Update(tree.Problems{notes: {Errors: originProblems}})
	m.Update(tree.GitStatuses{notes: git.Modified})

	return m
}

func treeRowsNamed(m *tree.Model, name string) []int {
	var rows []int

	for y := treeTop; y <= lastTreeRowY(); y++ {
		if rowShows(y, screenLines(m)[y], name) {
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

const (
	labelNearestGap = 1
	notFound        = -1
)

func labelColumn(m *tree.Model, y int, label string) int {
	line := screenLines(m)[y]
	i := strings.Index(line, label)

	if i < 0 {
		return notFound
	}

	return len([]rune(line[:i]))
}

func treePointerX() int {
	return treeWidth - sidebarCellLimit - labelNearestGap
}

func TestDragShowsNoHoverOnATreeRowThatIsNotTheDropTarget(t *testing.T) {
	useTrueColor(t)
	m, _ := dragProject(t)
	readmeY := mustTreeRow(t, m, readmeFile)
	nameEnd := labelColumn(m, readmeY, readmeFile) + len(readmeFile)
	plain := treeRowLookUpTo(m, readmeY, nameEnd)
	pressRow(t, m, notesFile)
	dragTo(m, treePointerX(), readmeY)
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
	moveAway(m)
	pressRow(t, m, notesFile)
	dragTo(m, treePointerX(), readmeY)
	dragOutsideAndRelease(m)

	if treeRowLook(m, readmeY) != plain {
		t.Fatal("after releasing in the editor, readme.md should not keep a hover from the drag")
	}

	moveTo(m, dragColumn, readmeY)

	if treeRowLook(m, readmeY) != hovered {
		t.Fatal("after release, hovering readme.md should highlight it again")
	}
}
