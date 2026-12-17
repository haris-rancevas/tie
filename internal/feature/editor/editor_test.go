package editor

import (
	"os"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"

	"tie/config"
	"tie/internal/core/buffer"
	"tie/internal/core/diag"
	"tie/internal/core/git"
	"tie/internal/feature/editor/highlighting"
	"tie/internal/ui"
	"tie/internal/ui/icons"
	"tie/internal/ui/theme"
)

func key(t tea.KeyType, r ...rune) tea.KeyMsg { return tea.KeyMsg{Type: t, Runes: r} }

func press(x, y int) tea.MouseMsg {
	return tea.MouseMsg{X: x, Y: y, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft}
}

func drag(x, y int) tea.MouseMsg {
	return tea.MouseMsg{X: x, Y: y, Action: tea.MouseActionMotion, Button: tea.MouseButtonLeft}
}

func textX(m *Model, displayCol int) int { return m.GutterWidth() + displayCol }

func newEd(src string) *Model {
	m := New("a.go", src, config.Default().Settings, config.Default().Keymap.Editor)
	m.SetSize(40, 5)
	m.View(true)

	return m
}

func TestTypingSelectingUndo(t *testing.T) {
	m := newEd("abc")
	m.Key(key(tea.KeyEnd))
	m.Key(key(tea.KeyRunes, 'd'))
	m.Key(key(tea.KeyShiftLeft))
	m.Key(key(tea.KeyShiftLeft))

	if got := m.Buf.SelectedText(); got != "cd" {
		t.Fatalf("shift select: %q", got)
	}

	m.Key(key(tea.KeyRunes, 'X'))

	if got := m.Buf.String(); got != "abX" {
		t.Fatalf("typing replaces selection: %q", got)
	}

	m.Key(key(tea.KeyCtrlZ))
	m.Key(key(tea.KeyCtrlZ))

	if got := m.Buf.String(); got != "abcd" {
		t.Fatalf("undo: %q", got)
	}
}

func TestMouseClickAccountsForGutterAndTabs(t *testing.T) {
	m := newEd("\tx := 1\nsecond")

	m.mouse(press(textX(m, 4), 0))

	if m.Buf.Cursor != (buffer.Pos{Row: 0, Col: 1}) {
		t.Fatalf("click on x: %v", m.Buf.Cursor)
	}

	m.mouse(press(99, 1))

	if m.Buf.Cursor != (buffer.Pos{Row: 1, Col: 6}) {
		t.Fatalf("click past eol: %v", m.Buf.Cursor)
	}
}

func TestDragSelects(t *testing.T) {
	m := newEd("hello world")
	m.mouse(press(textX(m, 0), 0))
	m.mouse(drag(textX(m, 5), 0))

	if got := m.Buf.SelectedText(); got != "hello" {
		t.Fatalf("drag: %q", got)
	}
}

func TestWheelScrollsWithoutMovingCursor(t *testing.T) {
	m := newEd(strings.Repeat("line\n", 50))
	m.mouse(tea.MouseMsg{Button: tea.MouseButtonWheelDown, Action: tea.MouseActionPress})

	if !m.screen.HiddenAbove() || m.Buf.Cursor.Row != 0 {
		t.Fatalf("cursor %v", m.Buf.Cursor)
	}

	if !strings.Contains(ansi.Strip(m.View(true)), "4 "+icons.UI().GutterRule+" line") {
		t.Fatal("view did not scroll")
	}
}

func TestFindSelectsMatch(t *testing.T) {
	m := newEd("foo\nbar foo")

	if !m.FindNext("FOO", false) {
		t.Fatal("not found")
	}

	if a, z, _ := m.Buf.Selection(); a != (buffer.Pos{Row: 1, Col: 4}) || z != (buffer.Pos{Row: 1, Col: 7}) {
		t.Fatalf("selection %v %v", a, z)
	}
}

func TestSyntaxColors(t *testing.T) {
	m := newEd("package main")
	plain := New("a.unknownext", "package main", config.Default().Settings, config.Default().Keymap.Editor)
	plain.SetSize(40, 5)

	if m.View(false) == plain.View(false) {
		t.Fatal("go file should be colored differently from plain text")
	}
}

func TestSelectAllAndShiftArrowsSelect(t *testing.T) {
	m := newEd("ab\ncd")
	m.Key(key(tea.KeyCtrlA))

	if m.Buf.SelectedText() != "ab\ncd" {
		t.Fatal("select all")
	}

	m.Key(key(tea.KeyCtrlHome))
	m.Key(key(tea.KeyShiftDown))
	m.Key(key(tea.KeyShiftRight))

	if got := m.Buf.SelectedText(); got != "ab\nc" {
		t.Fatalf("shift arrows: %q", got)
	}

	m.Key(key(tea.KeyShiftEnd))

	if got := m.Buf.SelectedText(); got != "ab\ncd" {
		t.Fatalf("shift end: %q", got)
	}
}

func TestCursorVisibleOnCR(t *testing.T) {
	m := newEd("ab\r\ncd")
	m.Key(key(tea.KeyEnd))
	m.Key(key(tea.KeyLeft))

	if !strings.Contains(m.View(true), "\x1b[7") {
		t.Fatal("cursor (reverse video) not drawn on CR")
	}
}

func footerColour(status string) string {
	style, _ := theme.GitStatus(status)

	return "\x1b[" + lipgloss.ColorProfile().FromColor(style.GetForeground()).Sequence(false) + "m"
}

func footerBackground(status string) string {
	style, _ := theme.GitStatus(status)

	return lipgloss.ColorProfile().FromColor(style.GetForeground()).Sequence(true)
}

func lineNumberCell(m *Model, row int) string {
	return strings.Split(m.View(false), "\n")[row]
}

func TestGitChangesColourTheGutterLineLikeTheFooter(t *testing.T) {
	m := newEd("same\nnew\nedited\ngone below")
	m.SetGitLines(map[int]git.LineChange{1: git.LineAdded, 2: git.LineModified, 3: git.LinesDeletedBelow})

	for row, status := range map[int]string{1: "added", 2: "modified", 3: "deleted"} {
		if cell := lineNumberCell(m, row); !strings.Contains(cell, footerColour(status)+icons.UI().GutterRule) || strings.Contains(cell, footerBackground(status)) {
			t.Errorf("line %d should draw its gutter line, not its number, in the footer's %s colour: %q", row+1, status, cell)
		}
	}

	if strings.Contains(lineNumberCell(m, 0), footerColour("added")) || strings.Contains(ansi.Strip(m.View(false)), "▎") {
		t.Fatalf("unchanged line coloured or change bars still drawn:\n%s", ansi.Strip(m.View(false)))
	}
}

func TestDiagnosticsMarkGutterAndUnderline(t *testing.T) {
	m := newEd("ok\nbad line")
	plain := ansi.Strip(m.View(false))
	m.SetDiagnostics([]diag.Diag{{Row: 1, Start: 0, End: 3, Severity: diag.SevError, Message: "boom"}})
	v := m.View(false)

	if !strings.Contains(ansi.Strip(v), icons.UI().Errors+" 1"+" 2") {
		t.Fatalf("gutter marker missing:\n%s", ansi.Strip(v))
	}

	if !strings.Contains(v, "\x1b[4") && !strings.Contains(v, ";4m") && !strings.Contains(v, ";4;") {
		t.Fatalf("no underline in %q", v)
	}

	if ansi.Strip(v) == plain {
		t.Fatal("diagnostics changed nothing")
	}

	if d, ok := m.screen.DiagAt(1); !ok || d.Message != "boom" {
		t.Fatal("DiagAt")
	}
}

func TestTextPosAtAndCursorScreen(t *testing.T) {
	m := newEd("\tab\nx")

	if p, ok := m.screen.TextPosAt(textX(m, 4), 0); !ok || p != (buffer.Pos{Row: 0, Col: 1}) {
		t.Fatalf("on text: %v %v", p, ok)
	}

	if _, ok := m.screen.TextPosAt(textX(m, 20), 0); ok {
		t.Fatal("past end of line is not text")
	}

	if _, ok := m.screen.TextPosAt(textX(m, -2), 0); ok {
		t.Fatal("gutter is not text")
	}

	m.Buf.MoveTo(buffer.Pos{Row: 0, Col: 2}, false)

	if x, y := m.CursorScreen(); x != textX(m, 5) || y != 0 {
		t.Fatalf("cursor screen %d,%d", x, y)
	}
}

type fakeClock struct{ now time.Time }

func (c *fakeClock) advance(d time.Duration) time.Time { c.now = c.now.Add(d); return c.now }

func editorWithClock(src string) (*Model, *fakeClock) {
	m := newEd(src)
	clock := &fakeClock{now: time.Unix(0, 0)}
	m.pointer.Now = func() time.Time { return clock.now }

	return m, clock
}

func clickTimes(m *Model, clock *fakeClock, x, y, times int, gap time.Duration) {
	for i := 0; i < times; i++ {
		clock.advance(gap)
		m.mouse(press(x, y))
		m.mouse(tea.MouseMsg{X: x, Y: y, Action: tea.MouseActionRelease})
	}
}

func TestDoubleClickSelectsWord(t *testing.T) {
	m, clock := editorWithClock("hello world")
	clickTimes(m, clock, textX(m, 7), 0, 2, 100*time.Millisecond)

	if got := m.Buf.SelectedText(); got != "world" {
		t.Fatalf("selected %q", got)
	}
}

func TestTripleClickSelectsLine(t *testing.T) {
	m, clock := editorWithClock("hello world\nnext")
	clickTimes(m, clock, textX(m, 7), 0, 3, 100*time.Millisecond)

	if got := m.Buf.SelectedText(); got != "hello world\n" {
		t.Fatalf("selected %q", got)
	}
}

func TestSlowClicksOnlyMoveTheCursor(t *testing.T) {
	m, clock := editorWithClock("hello world")
	clickTimes(m, clock, textX(m, 7), 0, 2, time.Second)

	if m.Buf.SelectedText() != "" {
		t.Fatal("slow clicks should not select")
	}
}

func narrowEditor(src string, textWidth int) *Model {
	m := New("a.txt", src, config.Default().Settings, config.Default().Keymap.Editor)
	m.SetSize(m.GutterWidth()+textWidth, 5)

	return m
}

func TestLongLinesWrapInsteadOfHiding(t *testing.T) {
	m := narrowEditor("abcdefghijKLMNOPQRSTuvwxy\nnext", 10)
	rows := strings.Split(ansi.Strip(m.View(false)), "\n")

	for i, want := range []string{"abcdefghij", "KLMNOPQRST", "uvwxy", "next"} {
		if !strings.Contains(rows[i], want) {
			t.Fatalf("row %d %q lacks %q", i, rows[i], want)
		}
	}

	if strings.Contains(rows[1], "1") || !strings.Contains(rows[3], "2") {
		t.Fatalf("line numbers only on a line's first row: %q / %q", rows[1], rows[3])
	}
}

func TestCursorOnWrappedRowIsFollowedAndPlaced(t *testing.T) {
	m := narrowEditor(strings.Repeat("x\n", 4)+strings.Repeat("a", 25), 10)
	m.Key(key(tea.KeyCtrlEnd))
	m.View(true)

	if x, y := m.CursorScreen(); y != 4 || x != m.GutterWidth()+5 {
		t.Fatalf("cursor screen %d,%d", x, y)
	}
}

func TestClickOnWrappedRowMapsIntoTheLine(t *testing.T) {
	m := narrowEditor("abcdefghijKLMNOPQRST", 10)
	m.View(true)
	m.mouse(press(m.GutterWidth()+2, 1))

	if m.Buf.Cursor != (buffer.Pos{Row: 0, Col: 12}) {
		t.Fatalf("cursor %v", m.Buf.Cursor)
	}
}

func TestWheelScrollsByVisualRows(t *testing.T) {
	m := narrowEditor(strings.Repeat("a", 50)+"\nlast", 10)
	m.screen.Scroll(3)

	if first := strings.Split(ansi.Strip(m.View(false)), "\n")[0]; !strings.Contains(first, "aaaaaaaaaa") || strings.Contains(first, "1") {
		t.Fatalf("expected the 4th wrapped row of line 1 at the top, got %q", first)
	}

	m.screen.Scroll(100)

	if first := strings.Split(ansi.Strip(m.View(false)), "\n")[0]; !strings.Contains(first, "last") {
		t.Fatalf("scrolling past the end stops at the last row, got %q", first)
	}
}

func TestWrapBreaksAtSpacesWhenPossible(t *testing.T) {
	m := narrowEditor("hello world foo\nabcdefghijklmnop", 8)
	rows := strings.Split(ansi.Strip(m.View(false)), "\n")

	for i, want := range []string{"hello ", "world ", "foo", "abcdefgh", "ijklmnop"} {
		if !strings.Contains(rows[i], want) {
			t.Fatalf("row %d %q lacks %q", i, rows[i], want)
		}
	}

	if strings.Contains(rows[0], "w") {
		t.Fatalf("word split across rows: %q", rows[0])
	}
}

func TestLanguageName(t *testing.T) {
	if got := newEd("package a").Language(); got != "Go" {
		t.Fatalf("go file: %q", got)
	}

	if got := New("notes.unknownext", "", config.Default().Settings, nil).Language(); got != "plaintext" {
		t.Fatalf("unknown file: %q", got)
	}
}

func TestNextDiagnosticWrapsAround(t *testing.T) {
	m := newEd("a\nb\nc")
	m.SetDiagnostics([]diag.Diag{{Row: 2, Start: 0, Severity: diag.SevError}, {Row: 0, Start: 0, Severity: diag.SevWarning}})
	m.GoTo(buffer.Pos{Row: 1})
	m.NextDiagnostic()

	if m.Buf.Cursor.Row != 2 {
		t.Fatalf("next: %v", m.Buf.Cursor)
	}

	m.NextDiagnostic()

	if m.Buf.Cursor.Row != 0 {
		t.Fatalf("wrap: %v", m.Buf.Cursor)
	}
}

func TestProblemCountsIgnoreInfoAndHints(t *testing.T) {
	m := newEd("a")
	m.SetDiagnostics([]diag.Diag{{Severity: diag.SevError}, {Severity: diag.SevError}, {Severity: diag.SevWarning}, {Severity: diag.SevInfo}, {Severity: diag.SevHint}})
	_, errors := m.ProblemPosition(diag.SevError)
	_, warnings := m.ProblemPosition(diag.SevWarning)

	if errors != 2 || warnings != 1 {
		t.Fatalf("errors %d warnings %d", errors, warnings)
	}
}

func TestStepThroughProblemsShowsWhereTheCursorIs(t *testing.T) {
	m := newEd("aaa\nbbb\nccc")
	m.SetDiagnostics([]diag.Diag{{Row: 2, Start: 0, End: 3, Severity: diag.SevError}, {Row: 1, Start: 0, End: 3, Severity: diag.SevInfo}, {Row: 0, Start: 1, End: 2, Severity: diag.SevError}})

	if index, total := m.ProblemPosition(diag.SevError); index != 0 || total != 2 {
		t.Fatalf("off a problem: %d/%d", index, total)
	}

	for _, want := range []int{1, 2, 1} {
		m.NextDiagnostic()

		if index, _ := m.ProblemPosition(diag.SevError); index != want {
			t.Fatalf("at %v: index %d, want %d", m.Buf.Cursor, index, want)
		}
	}
}

func TestDefinitionLinkIsUnderlined(t *testing.T) {
	defer lipgloss.SetColorProfile(lipgloss.ColorProfile())
	lipgloss.SetColorProfile(termenv.TrueColor)
	m := newEd("hello world\n")
	plain := m.View(true)
	m.screen.SetLink(buffer.Pos{Row: 0, Col: 6}, buffer.Pos{Row: 0, Col: 11})

	if m.View(true) == plain || !strings.Contains(m.View(true), "4m") {
		t.Fatal("link should be underlined")
	}

	m.screen.ClearLink()

	if m.View(true) != plain {
		t.Fatal("clearing the link restores the line")
	}
}

func TestHiddenAboveAndBelowFollowTheScroll(t *testing.T) {
	m := New("a.txt", strings.Repeat("line\n", 30), config.Default().Settings, config.Default().Keymap.Editor)
	m.SetSize(40, 10)

	if m.screen.HiddenAbove() || !m.screen.HiddenBelow() {
		t.Fatal("at the top only the end is hidden")
	}

	m.screen.Scroll(100)

	if !m.screen.HiddenAbove() || m.screen.HiddenBelow() {
		t.Fatal("at the bottom only the start is hidden")
	}

	short := New("b.txt", "one\ntwo\n", config.Default().Settings, config.Default().Keymap.Editor)
	short.SetSize(40, 10)

	if short.screen.HiddenAbove() || short.screen.HiddenBelow() {
		t.Fatal("a file that fits hides nothing")
	}
}

func TestScopeAtCursorIsTheInnermostEnclosingSymbol(t *testing.T) {
	m := New("x.go", "a\nb\nc\nd\ne\n", config.Default().ResolvedSettings(), nil)
	m.scopes = []Scope{{Name: "Server", FirstRow: 0, LastRow: 4}, {Name: "Server.Start", FirstRow: 2, LastRow: 3}}

	for row, want := range map[int]string{0: "Server", 2: "Server.Start", 3: "Server.Start", 4: "Server", 5: ""} {
		m.Buf.Cursor.Row = row

		if got := m.SymbolAtCursor(); got != want {
			t.Errorf("row %d: %q, want %q", row, got, want)
		}
	}
}

func TestNextOfOneKindSkipsTheOtherAndWraps(t *testing.T) {
	m := newEd("a\nb\nc\nd")
	m.SetDiagnostics([]diag.Diag{{Row: 2, Severity: diag.SevError}, {Row: 0, Severity: diag.SevWarning}, {Row: 3, Severity: diag.SevWarning}})
	m.GoTo(buffer.Pos{Row: 1})

	for _, want := range []int{3, 0, 3} {
		m.NextOf(diag.SevWarning)

		if m.Buf.Cursor.Row != want {
			t.Fatalf("cursor row %d, want %d", m.Buf.Cursor.Row, want)
		}
	}
}

func TestProblemsAreMarkedInTheGutterWithoutTheirMessage(t *testing.T) {
	m := New("x.go", "let tx = 1\n", config.Default().ResolvedSettings(), nil)
	m.SetSize(60, 2)
	m.SetDiagnostics([]diag.Diag{{Row: 0, Start: 4, End: 6, Severity: diag.SevWarning, Message: "unused variable"}})
	row := strings.Split(ansi.Strip(m.View(false)), "\n")[0]

	if !strings.Contains(row, icons.UI().Warnings+" 1") || strings.Contains(row, "unused") {
		t.Fatalf("row %q", row)
	}
}

func TestWordBeforeCursorIsWhatCompletionReplaces(t *testing.T) {
	cases := []struct {
		line   string
		col    int
		start  int
		prefix string
	}{
		{"fmt.Pri", 7, 4, "Pri"},
		{"fmt.", 4, 4, ""},
		{"  $el_2", 7, 2, "$el_2"},
		{"x := café", 9, 5, "café"},
	}

	for _, c := range cases {
		m := newEd(c.line)
		m.GoTo(buffer.Pos{Col: c.col})
		start, prefix := m.WordBeforeCursor()

		if start != (buffer.Pos{Col: c.start}) || prefix != c.prefix {
			t.Errorf("%q: start %v prefix %q", c.line, start, prefix)
		}
	}
}

func TestGutterShowsEachProblemLineWithADotAndItsCount(t *testing.T) {
	m := New("x.go", strings.Repeat("x\n", 11), config.Default().ResolvedSettings(), nil)
	m.SetSize(40, 12)
	many := make([]diag.Diag, 12)

	for i := range many {
		many[i] = diag.Diag{Row: 9, Severity: diag.SevError}
	}

	m.SetDiagnostics(append([]diag.Diag{
		{Row: 0, Severity: diag.SevError},
		{Row: 1, Severity: diag.SevError}, {Row: 1, Severity: diag.SevWarning}, {Row: 1, Severity: diag.SevWarning}, {Row: 1, Severity: diag.SevHint},
		{Row: 2, Severity: diag.SevHint},
	}, many...))
	errs := func(label string) string { return icons.UI().Errors + " " + label }
	lines := strings.Split(ansi.Strip(m.View(false)), "\n")

	for row, want := range map[int]string{0: errs("1") + "  1 ", 1: errs("3") + "  2 ", 2: icons.UI().Problem + "  3 ", 9: errs("9+") + " 10 "} {
		if !strings.Contains(lines[row], want) {
			t.Errorf("row %d gutter %q, want %q", row, lines[row], want)
		}
	}
}

func TestWideErrorCountKeepsCodeAligned(t *testing.T) {
	cfg := config.Default()
	defer icons.Configure(cfg.Icons)
	cfg.Icons.UI.Errors = "XX"
	icons.Configure(cfg.Icons)
	m := New("x.go", "first\nsecond", cfg.ResolvedSettings(), nil)
	m.SetSize(40, 2)
	var problems []diag.Diag
	for range 10 {
		problems = append(problems, diag.Diag{Row: 0, Severity: diag.SevError})
	}
	m.SetDiagnostics(problems)
	lines := strings.Split(ansi.Strip(m.View(false)), "\n")
	if !strings.Contains(lines[0], "XX 9+") || strings.Index(lines[0], "first") != strings.Index(lines[1], "second") {
		t.Fatalf("overflow count shifted the code: %q", lines)
	}
}

func TestCursorOnATabIsOneCellWide(t *testing.T) {
	m := newEd("\tx")
	line := strings.Split(m.View(true), "\n")[0]
	start := strings.Index(line, "\x1b[7")

	if start < 0 {
		t.Fatalf("cursor not drawn: %q", line)
	}

	reversed := line[start:]
	reversed = reversed[strings.Index(reversed, "m")+1:]

	if text := reversed[:strings.Index(reversed, "\x1b")]; text != " " {
		t.Fatalf("cursor covers %q, want one cell", text)
	}
}

func TestTheGutterIsTheNumberThenARuleThenTheCode(t *testing.T) {
	m := newEd("first line that is long enough to wrap onto the next row\nsecond")
	rule := icons.UI().GutterRule
	rows := screenRows(m)

	if !strings.Contains(rows[0], "1 "+rule+" first") {
		t.Fatalf("number, space, rule, space, code: %q", rows[0])
	}

	for _, row := range rows {
		if !strings.Contains(row, " "+rule+" ") {
			t.Fatalf("the rule runs down every row, wrapped and past the end: %q", row)
		}
	}
}

func largeGoSource() string {
	return "package main\n" + strings.Repeat("var x = 1 // filler\n", 5000)
}

func TestLargeFilesDrawAtOnceAndAreColoredInTheBackground(t *testing.T) {
	src := largeGoSource()
	m := newEd(src)
	plain := New("a.unknownext", src, config.Default().Settings, config.Default().Keymap.Editor)
	plain.SetSize(40, 5)

	if m.View(false) != plain.View(false) {
		t.Fatal("a large file should draw before its colours are worked out")
	}

	work := m.Highlight()

	if work == nil {
		t.Fatal("a large file should be coloured by a background command")
	}

	if m.Highlight() != nil {
		t.Fatal("only one colouring runs at a time")
	}

	if !highlighting.Highlighted(work()) {
		t.Fatal("the finished colours should be taken")
	}

	if m.View(false) == plain.View(false) {
		t.Fatal("a large go file should be coloured once the background work is in")
	}
}

func TestSmallFilesAreColoredWithoutBackgroundWork(t *testing.T) {
	m := newEd("package main")

	if m.Highlight() != nil {
		t.Fatal("a small file needs no background colouring")
	}
}

func TestPublishedProblemsSurviveReuseOfTheServerBatch(t *testing.T) {
	m := newEd("bad line")
	batch := []diag.Diag{{Row: 0, Start: 0, End: 3, Severity: diag.SevError, Message: "bad name"}}
	m.SetDiagnostics(batch)
	batch[0].Message = "another file"

	if got := m.ProblemsAt(buffer.Pos{}); len(got) != 1 || got[0].Message != "bad name" {
		t.Fatalf("hover should still describe this file, got %v", got)
	}
}

func TestMain(m *testing.M) {
	ui.Configure(config.Builtin())

	lipgloss.SetColorProfile(termenv.TrueColor)
	os.Exit(m.Run())
}

func TestCtrlNPicksMatchesThatAllTakeTheTypedText(t *testing.T) {
	m := newEd("a := a + a")
	m.Key(key(tea.KeyCtrlN))
	m.Key(key(tea.KeyCtrlN))
	m.Key(key(tea.KeyRunes, 'b'))

	if got := m.Buf.String(); got != "b := b + a" {
		t.Fatalf("got %q", got)
	}

	m.Key(key(tea.KeyEsc))
	m.Key(key(tea.KeyRunes, 'c'))

	if got := m.Buf.String(); got != "b := bc + a" {
		t.Fatalf("esc should leave only the newest cursor: %q", got)
	}
}

func TestDraggingTheMinimapSliderScrollsAndClickingJumps(t *testing.T) {
	m := New("a.go", strings.Repeat("line\n", 399)+"line", config.Default().Settings, config.Default().Keymap.Editor)
	m.SetSize(80, 10)
	m.View(true)
	x := 80 - 1

	m.mouse(press(x, 0))
	m.mouse(drag(x, 7))

	if top := m.screen.VisibleRows()[0].Line; top != 390 {
		t.Fatalf("dragging the slider to the bottom should show the end, top is line %d", top)
	}

	m.mouse(tea.MouseMsg{X: x, Y: 7, Action: tea.MouseActionRelease, Button: tea.MouseButtonLeft})
	m.mouse(press(x, 0))

	if top := m.screen.VisibleRows()[0].Line; top >= 390 || top < 300 {
		t.Fatalf("clicking above the slider should jump to that part of the map, top is line %d", top)
	}

	if m.Buf.HasSel || m.Buf.Cursor != (buffer.Pos{}) {
		t.Fatal("the minimap should scroll without moving the cursor or selecting")
	}
}

func TestTheMinimapCanBeTurnedOff(t *testing.T) {
	settings := config.Default().Settings
	settings.Minimap = false
	m := New("a.go", "package a", settings, nil)
	m.SetSize(80, 10)

	if m.screen.MinimapShown() || m.screen.TextWidth() != 80-m.GutterWidth() {
		t.Fatal("with the minimap off the code should use the full width")
	}
}
