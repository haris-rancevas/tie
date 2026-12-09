package app

import (
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

const (
	treePointerColumn     = dragColumn + dragJitter
	noBackground          = ""
	sgrParamSeparator     = ";"
	sgrResetParam         = "0"
	sgrDefaultBackground  = "49"
	sgrBackground         = "48"
	sgrForeground         = "38"
	sgrUnderlineColor     = "58"
	sgrTrueColor          = "2"
	sgrPalette            = "5"
	sgrTrueColorParams    = 5
	sgrPaletteParams      = 3
	firedMessageWaitLimit = 2 * time.Second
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
		for _, r := range piece {
			for range ansi.StringWidth(string(r)) {
				cells = append(cells, bg)
			}
		}

		if i < len(codes) {
			bg = backgroundAfter(bg, codes[i])
		}
	}

	return cells
}

func rowBackgrounds(m *Model, y, end int) []string {
	cells := cellBackgrounds(styledLine(m, y))

	return cells[min(sidebarPadding, len(cells)):min(end, len(cells))]
}

func treeRowName(m *Model, y int) string {
	fields := strings.Fields(sidebarCell(m, screenLines(m)[y]))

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

func assertBand(t *testing.T, m *Model, band []string) {
	t.Helper()
	shown := screen(m)
	bandBackground := noBackground

	for y := treeTop; y <= lastTreeRowY(m); y++ {
		name := treeRowName(m, y)
		cells := rowBackgrounds(m, y, m.sidebarWidth())
		bg, even := uniform(cells)

		if even && bg == selectedBackground() {
			continue
		}

		switch {
		case slices.Contains(band, name) && (!even || bg == noBackground):
			t.Fatalf("%s should be inside the drop band, one background across its row, found %q:\n%s", name, cells, shown)
		case slices.Contains(band, name) && bandBackground != noBackground && bg != bandBackground:
			t.Fatalf("%s should share the band's background %q, found %q:\n%s", name, bandBackground, bg, shown)
		case slices.Contains(band, name):
			bandBackground = bg
		case name != "" && slices.ContainsFunc(cells, func(c string) bool { return c != noBackground }):
			t.Fatalf("%s is outside the drop band %q and should have no background, found %q:\n%s", name, band, cells, shown)
		}
	}
}

func treeTexts(m *Model) []string {
	var texts []string
	lines := screenLines(m)

	for y := treeTop; y <= lastTreeRowY(m); y++ {
		texts = append(texts, sidebarCell(m, lines[y]))
	}

	return texts
}

func assertTreeRowsUnchanged(t *testing.T, m *Model, before []string) {
	t.Helper()
	after := treeTexts(m)

	for i := range before {
		if before[i] != after[i] {
			t.Fatalf("tree row %d should be as before the drag:\nbefore %q\nnow    %q\n%s", treeTop+i, before[i], after[i], screen(m))
		}
	}
}

func runWithin(cmd tea.Cmd, limit time.Duration) (tea.Msg, bool) {
	done := make(chan tea.Msg, 1)
	go func() { done <- cmd() }()

	select {
	case msg := <-done:
		return msg, true
	case <-time.After(limit):
		return nil, false
	}
}

func firedMessages(cmd tea.Cmd) []tea.Msg {
	if cmd == nil {
		return nil
	}

	msg, ok := runWithin(cmd, firedMessageWaitLimit)

	if !ok || msg == nil {
		return nil
	}

	batch, isBatch := msg.(tea.BatchMsg)

	if !isBatch {
		return []tea.Msg{msg}
	}

	var msgs []tea.Msg

	for _, next := range batch {
		msgs = append(msgs, firedMessages(next)...)
	}

	return msgs
}

func deliverMessages(m *Model, msgs []tea.Msg) {
	for _, msg := range msgs {
		m.Update(msg)
	}
}

func docsOpened(t *testing.T) *Model {
	t.Helper()
	m, _ := dragProject(t)
	clickRow(t, m, docsFolder)

	return m
}

func dragOver(t *testing.T, m *Model, from string, y int) {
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
	x, y := outsideExplorer(m)
	dragTo(m, x, y)
	assertBand(t, m, nil)
}
