package app

import (
	"slices"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/muesli/termenv"

	"tie/internal/ui/theme"
)

const (
	imageBelowPointer = 1
	repeatedMotions   = 2
)

func selectedBackground() string {
	return strings.TrimSuffix(strings.TrimPrefix(termenv.TrueColor.Color(string(theme.SelBg)).Sequence(true), "\x1b["), "m")
}

func rowText(m *Model, y int) string {
	return strings.TrimSpace(sidebarCell(m, screenLines(m)[y]))
}

func rowIndentAt(m *Model, y int) int {
	return leadingSpaces(sidebarCell(m, screenLines(m)[y]))
}

func endOfTreeY(m *Model) int {
	y := treeTop

	for y <= lastTreeRowY(m) && rowText(m, y) != "" {
		y++
	}

	return y
}

func assertImageAt(t *testing.T, m *Model, y int, text string, indent int) {
	t.Helper()

	if rowText(m, y) != text || rowIndentAt(m, y) != indent {
		t.Fatalf("line %d should show the drag image %q indented %d, found %q indented %d:\n%s", y, text, indent, rowText(m, y), rowIndentAt(m, y), screen(m))
	}
}

func assertShiftedAround(t *testing.T, m *Model, before []string, pointerY int) {
	t.Helper()
	after := treeTexts(m)

	for i := range before {
		y := treeTop + i
		below := y > pointerY+imageBelowPointer

		switch {
		case y <= pointerY && after[i] != before[i]:
			t.Fatalf("with the pointer on line %d, row %d should stay put:\nbefore %q\nnow    %q\n%s", pointerY, y, before[i], after[i], screen(m))
		case below && after[i] != before[i-imageBelowPointer]:
			t.Fatalf("with the pointer on line %d, row %d should show the row from one line up:\nbefore %q\nnow    %q\n%s", pointerY, y, before[i-imageBelowPointer], after[i], screen(m))
		}
	}
}

func TestDragImageIsInsertedBelowThePointerAtTheTargetsChildLevelPushingRowsDown(t *testing.T) {
	m := docsOpened(t)
	notesY := mustTreeRow(t, m, notesFile)
	before := withoutRow(treeTexts(m), notesY)
	notes := rowText(m, notesY)
	childIndent := rowIndent(t, m, guideFile)
	docsY := mustTreeRow(t, m, docsFolder)
	dragOver(t, m, notesFile, docsY)
	assertImageAt(t, m, docsY+imageBelowPointer, notes, childIndent)
	assertShiftedAround(t, m, before, docsY)
}

func TestDragImageOverEmptySpaceFollowsTheLastRowAtRootLevel(t *testing.T) {
	m := docsOpened(t)
	guide := rowText(m, mustTreeRow(t, m, guideFile))
	rootIndent := rowIndent(t, m, notesFile)
	endY := endOfTreeY(m) - imageBelowPointer
	dragOver(t, m, guideFile, endY+imageBelowPointer)
	assertImageAt(t, m, endY, guide, rootIndent)
}

func TestDragImageOverTheProjectHeaderSitsAtTheTopAtRootLevel(t *testing.T) {
	m := docsOpened(t)
	guide := rowText(m, mustTreeRow(t, m, guideFile))
	rootIndent := rowIndent(t, m, notesFile)
	dragOver(t, m, guideFile, projectHeaderY)
	assertImageAt(t, m, treeTop, guide, rootIndent)
}

func TestDragImageOverItsOwnFolderKeepsItsCurrentIndent(t *testing.T) {
	m := docsOpened(t)
	guideY := mustTreeRow(t, m, guideFile)
	guide, ownIndent := rowText(m, guideY), rowIndentAt(m, guideY)
	docsY := mustTreeRow(t, m, docsFolder)
	dragOver(t, m, guideFile, docsY)
	assertImageAt(t, m, docsY+imageBelowPointer, guide, ownIndent)
}

func TestDragImageHasTheSelectedRowBackgroundAndTheHoveredRowStaysBanded(t *testing.T) {
	useTrueColor(t)
	m := docsOpened(t)
	docsY := mustTreeRow(t, m, docsFolder)
	dragOver(t, m, notesFile, docsY)
	image := rowBackgrounds(m, docsY+imageBelowPointer, m.sidebarWidth()-sidebarCellLimit)

	if bg, even := uniform(image); !even || bg != selectedBackground() {
		t.Fatalf("the drag image should have the selected-row background across the row, found %q:\n%s", image, screen(m))
	}

	if bg, even := uniform(rowBackgrounds(m, docsY, m.sidebarWidth())); !even || bg == noBackground || bg == selectedBackground() {
		t.Fatalf("docs under the pointer should keep the band background, found %q:\n%s", bg, screen(m))
	}
}

func TestDragImageOnTheLastVisibleLineIsCutOffAndTheTargetStaysBanded(t *testing.T) {
	useTrueColor(t)
	m, _ := dragProject(t)
	clickRow(t, m, srcFolder)
	m.Update(tea.WindowSizeMsg{Width: 80, Height: treeTop + footerGap + 1 + visibleTreeRows})
	pressAndLeave(t, m, mainFile)
	before := treeTexts(m)
	dragTo(m, treePointerColumn, lastVisibleTreeY)
	assertTreeRowsUnchanged(t, m, before)

	if bg, even := uniform(rowBackgrounds(m, lastVisibleTreeY, m.sidebarWidth())); !even || bg == noBackground {
		t.Fatalf("notes.txt under the pointer should stay banded, found %q:\n%s", bg, screen(m))
	}
}

func treeLinesDownThenUp(from, to int) []int {
	var down []int

	for y := from; y < to; y++ {
		down = append(down, y)
	}

	up := slices.Clone(down)
	slices.Reverse(up)

	return append(down, up...)
}

func withoutRow(texts []string, y int) []string {
	i := y - treeTop

	return append(slices.Delete(slices.Clone(texts), i, i+1), texts[len(texts)-1])
}

func TestDragMovingLineByLineDownThenUpKeepsTheRowUnderThePointerStill(t *testing.T) {
	m := docsOpened(t)
	readmeY := mustTreeRow(t, m, readmeFile)
	before := withoutRow(treeTexts(m), readmeY)
	pressRow(t, m, readmeFile)

	for _, y := range treeLinesDownThenUp(treeTop, readmeY) {
		dragTo(m, treePointerColumn, y)
		shown := m.View()

		for range repeatedMotions {
			dragTo(m, treePointerColumn, y)

			if m.View() != shown {
				t.Fatalf("another motion on line %d should leave the screen unchanged:\n%s", y, screen(m))
			}
		}

		assertShiftedAround(t, m, before, y)
	}
}
