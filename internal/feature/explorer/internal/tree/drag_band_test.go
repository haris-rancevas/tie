package tree_test

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"tie/internal/feature/explorer/internal/tree"
)

const (
	treePointerColumn    = dragColumn + dragJitter
	noBackground         = ""
	sgrParamSeparator    = ";"
	sgrResetParam        = "0"
	sgrDefaultBackground = "49"
	sgrBackground        = "48"
	sgrForeground        = "38"
	sgrUnderlineColor    = "58"
	sgrTrueColor         = "2"
	sgrPalette           = "5"
	sgrTrueColorParams   = 5
	sgrPaletteParams     = 3
)

var sgrSequence = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func colorParams(params []string, i int) int {
	if i+1 >= len(params) {
		return 1
	}

	switch params[i+1] {
	case sgrTrueColor:
		return sgrTrueColorParams
	case sgrPalette:
		return sgrPaletteParams
	default:
		return 1
	}
}

func backgroundAfter(bg, code string) string {
	params := strings.Split(strings.TrimSuffix(strings.TrimPrefix(code, "\x1b["), "m"), sgrParamSeparator)

	for i := 0; i < len(params); i++ {
		switch params[i] {
		case "", sgrResetParam, sgrDefaultBackground:
			bg = noBackground
		case sgrBackground:
			n := colorParams(params, i)
			bg = strings.Join(params[i:min(i+n, len(params))], sgrParamSeparator)
			i += n - 1
		case sgrForeground, sgrUnderlineColor:
			i += colorParams(params, i) - 1
		}
	}

	return bg
}

func cellBackgrounds(line string) []string {
	var cells []string
	bg := noBackground
	text := sgrSequence.Split(line, -1)
	codes := sgrSequence.FindAllString(line, -1)

	for i, piece := range text {
		for range ansi.StringWidth(piece) {
			cells = append(cells, bg)
		}

		if i < len(codes) {
			bg = backgroundAfter(bg, codes[i])
		}
	}

	return cells
}

func rowBackgrounds(m *tree.Model, y, end int) []string {
	cells := cellBackgrounds(styledLine(m, y))

	return cells[:min(end, len(cells))]
}

func treeRowName(m *tree.Model, y int) string {
	fields := strings.Fields(sidebarCell(screenLines(m)[y]))

	if len(fields) == 0 {
		return ""
	}

	return fields[len(fields)-1]
}

func uniform(cells []string) (string, bool) {
	if len(cells) == 0 || slices.ContainsFunc(cells, func(c string) bool { return c != cells[0] }) {
		return noBackground, false
	}

	return cells[0], true
}

type bandCheck struct {
	band       []string
	background string
}

func (b *bandCheck) problem(name string, cells []string) string {
	bg, even := uniform(cells)

	switch {
	case even && bg == selectedBackground():
		return ""
	case slices.Contains(b.band, name):
		return b.bandRowProblem(name, cells)
	case name != "" && slices.ContainsFunc(cells, func(c string) bool { return c != noBackground }):
		return fmt.Sprintf("%s is outside the drop band %q and should have no background, found %q", name, b.band, cells)
	}

	return ""
}

func (b *bandCheck) bandRowProblem(name string, cells []string) string {
	bg, even := uniform(cells)

	switch {
	case !even || bg == noBackground:
		return fmt.Sprintf("%s should be inside the drop band, one background across its row, found %q", name, cells)
	case b.background != noBackground && bg != b.background:
		return fmt.Sprintf("%s should share the band's background %q, found %q", name, b.background, bg)
	}

	b.background = bg

	return ""
}

func assertBand(t *testing.T, m *tree.Model, band []string) {
	t.Helper()
	check := bandCheck{band: band}

	for y := treeTop; y <= lastTreeRowY(); y++ {
		if problem := check.problem(treeRowName(m, y), rowBackgrounds(m, y, treeWidth)); problem != "" {
			t.Fatalf("%s:\n%s", problem, screen(m))
		}
	}
}

func treeTexts(m *tree.Model) []string {
	var texts []string
	lines := screenLines(m)

	for y := treeTop; y <= lastTreeRowY(); y++ {
		texts = append(texts, sidebarCell(lines[y]))
	}

	return texts
}

func assertTreeRowsUnchanged(t *testing.T, m *tree.Model, before []string) {
	t.Helper()
	after := treeTexts(m)

	for i := range before {
		if before[i] != after[i] {
			t.Fatalf("tree row %d should be as before the drag:\nbefore %q\nnow    %q\n%s", treeTop+i, before[i], after[i], screen(m))
		}
	}
}

func docsOpened(t *testing.T) *tree.Model {
	t.Helper()
	m, _ := dragProject(t)
	clickRow(t, m, docsFolder)

	return m
}

func dragOver(t *testing.T, m *tree.Model, from string, y int) {
	t.Helper()
	pressRow(t, m, from)
	dragTo(m, treePointerColumn, y)
}

func TestDragOverAnOpenFolderBandsItAndItsVisibleContents(t *testing.T) {
	useTrueColor(t)
	m := docsOpened(t)
	dragOver(t, m, notesFile, mustTreeRow(t, m, docsFolder))
	assertBand(t, m, []string{docsFolder, draftsFolder, guideFile})
}

func TestDragOverAFileBandsItsFolderAndThatFoldersVisibleContents(t *testing.T) {
	useTrueColor(t)
	m := docsOpened(t)
	dragOver(t, m, notesFile, mustTreeRow(t, m, guideFile))
	assertBand(t, m, []string{docsFolder, draftsFolder, guideFile})
}

func TestDragOverAClosedFolderBandsOnlyItsRow(t *testing.T) {
	useTrueColor(t)
	m := docsOpened(t)
	pressAndLeave(t, m, guideFile)
	dragTo(m, treePointerColumn, mustTreeRow(t, m, srcFolder))
	assertBand(t, m, []string{srcFolder})
}

func TestDragOverEmptySpaceBandsTheWholeTree(t *testing.T) {
	useTrueColor(t)
	m := docsOpened(t)
	dragOver(t, m, guideFile, treeY(emptyTreeRow))
	assertBand(t, m, []string{docsFolder, draftsFolder, guideFile, srcFolder, notesFile, readmeFile})
}

func TestDragOverTheProjectHeaderBandsTheWholeTree(t *testing.T) {
	useTrueColor(t)
	m := docsOpened(t)
	dragOver(t, m, guideFile, projectHeaderY)
	assertBand(t, m, []string{docsFolder, draftsFolder, guideFile, srcFolder, notesFile, readmeFile})
}

func TestDragOverItsOwnFolderShowsNoBand(t *testing.T) {
	useTrueColor(t)
	m := docsOpened(t)
	dragOver(t, m, draftsFolder, mustTreeRow(t, m, docsFolder))
	assertBand(t, m, nil)
}

func TestDragOutsideTheExplorerShowsNoBand(t *testing.T) {
	useTrueColor(t)
	m := docsOpened(t)
	dragOver(t, m, notesFile, mustTreeRow(t, m, docsFolder))
	dragAway(m)
	assertBand(t, m, nil)
}
