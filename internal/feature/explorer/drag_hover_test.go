package explorer

import (
	"strings"
	"testing"
)

const (
	labelNearestGap = 1
	notFound        = -1
)

func labelColumn(m *Model, y int, label string) int {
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
