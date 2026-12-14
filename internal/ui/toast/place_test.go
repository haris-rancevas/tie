package toast

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

const (
	screenWidth = 20
	screenRows  = 5
	anchorRow   = 4
)

func blankScreen() string {
	return strings.TrimSuffix(strings.Repeat(strings.Repeat(" ", screenWidth)+"\n", screenRows), "\n")
}

func TestAToastSitsAboveItsAnchorAndInsideTheScreen(t *testing.T) {
	var toast Toast
	toast.Show("Copied", screenWidth, anchorRow)
	rows := strings.Split(ansi.Strip(toast.Place(blankScreen(), screenWidth)), "\n")
	shownOn := -1

	for i, row := range rows {
		if strings.Contains(row, "Copied") {
			shownOn = i
		}

		if ansi.StringWidth(row) != screenWidth {
			t.Fatalf("row %d is %d wide, the toast spilled past the screen", i, ansi.StringWidth(row))
		}
	}

	if shownOn < 0 || shownOn >= anchorRow {
		t.Fatalf("toast on row %d, want above row %d:\n%s", shownOn, anchorRow, strings.Join(rows, "\n"))
	}
}

func TestAHiddenToastLeavesTheScreenAlone(t *testing.T) {
	var toast Toast

	if toast.Place(blankScreen(), screenWidth) != blankScreen() {
		t.Fatal("a hidden toast should not change the screen")
	}
}
