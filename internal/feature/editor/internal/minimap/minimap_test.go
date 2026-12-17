package minimap

import (
	"image"
	"os"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"

	"tie/config"
	"tie/internal/core/git"
	"tie/internal/ui/theme"
)

func TestMain(m *testing.M) {
	theme.Apply(config.Default().Theme)
	os.Exit(m.Run())
}

func lines(text string) [][]rune {
	var out [][]rune

	for _, l := range strings.Split(text, "\n") {
		out = append(out, []rune(l))
	}

	return out
}

func red(int, int) lipgloss.Color { return "#ff0000" }

func longFile(n int) Map {
	return Map{Lines: lines(strings.Repeat("x\n", n-1) + "x"), Height: 10, TabWidth: 4, Color: red}
}

func TestEachCharacterIsAColoredStrokeOnItsLine(t *testing.T) {
	m := Map{Lines: lines("ab\n\tc"), Height: 10, TabWidth: 4, FirstShown: 0, LastShown: 1, Color: red}
	img := m.Image().(*image.RGBA)

	if c := img.RGBAAt(codeLeft, 0); c.R == 0 || c.G != 0 {
		t.Fatalf("a's stroke should be red, got %v", c)
	}

	if c := img.RGBAAt(codeLeft+4, linePitch); c.R == 0 || c.G != 0 {
		t.Fatalf("c sits after a four-column tab, got %v", c)
	}
}

func TestChangedLinesGetAGitBar(t *testing.T) {
	m := Map{Lines: lines("a\nb"), Height: 10, TabWidth: 4, LastShown: 1, Color: red, Git: map[int]git.LineChange{1: git.LineAdded}}
	img := m.Image().(*image.RGBA)

	if img.RGBAAt(0, linePitch) == img.RGBAAt(0, 0) {
		t.Fatal("the added line should have a coloured bar the unchanged line lacks")
	}
}

func TestALongFileKeepsItsScaleAndScrollsWithTheView(t *testing.T) {
	m := longFile(1000)
	m.FirstShown, m.LastShown = 0, 9

	if m.Top() != 0 || m.Rows() != 10 {
		t.Fatalf("at the start the map shows the first lines: top %d rows %d", m.Top(), m.Rows())
	}

	m.FirstShown, m.LastShown = 990, 999

	if m.Top() != 1000-m.capacity() {
		t.Fatalf("at the end the map shows the last lines, top %d", m.Top())
	}

	if top, bottom := m.Slider(); bottom != m.Rows()-1 || top > bottom {
		t.Fatalf("the slider should sit at the bottom, rows %d-%d", top, bottom)
	}
}

func TestDraggingTheSliderToTheBottomReachesTheEnd(t *testing.T) {
	m := longFile(1000)
	m.FirstShown, m.LastShown = 0, 9

	if got := m.FirstShownForSlider(m.Rows() - 3); got != 990 {
		t.Fatalf("slider at the bottom should show the last lines, got %d", got)
	}
}

func TestTheSliderTakesTheColourOfChangedLines(t *testing.T) {
	m := Map{Lines: lines("a\nb\nc"), Height: 10, TabWidth: 4, LastShown: 2, Color: red, Git: map[int]git.LineChange{1: git.LineModified}}
	img := m.Image().(*image.RGBA)
	x := Cols*pxPerCol - 1

	if img.RGBAAt(x, linePitch) == img.RGBAAt(x, 0) {
		t.Fatal("the modified line's slider band should differ from the plain band")
	}
}
