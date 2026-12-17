package statusbar

import (
	"slices"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"

	"tie/config"
	"tie/internal/core/diag"
	"tie/internal/feature/editor"
	"tie/internal/ui/icons"
	"tie/internal/ui/theme"
)

const width = 40

func TestLeftAndRightSegmentsWithClickableActions(t *testing.T) {
	var bar bar
	sources := map[string]source{
		"name":  func() segment { return plain("main.go") },
		"lines": func() segment { return button("LF", "toggle", theme.StatusMuted) },
		"empty": func() segment { return segment{} },
	}

	line := ansi.Strip(bar.View(width, config.StatusBar{Left: []string{"name", "empty"}, Right: []string{"lines", "unknown"}}, sources))

	if len([]rune(line)) != width || !strings.HasPrefix(strings.TrimSpace(line), "main.go") || !strings.HasSuffix(strings.TrimSpace(line), "LF") {
		t.Fatalf("line %q", line)
	}

	if got := bar.ActionAt(strings.Index(line, "LF")); got != "toggle" {
		t.Fatalf("action at LF %q", got)
	}

	if got := bar.ActionAt(strings.Index(line, "main.go")); got != "" {
		t.Fatalf("plain text should not be clickable, got %q", got)
	}
}

func TestOnlyNonZeroProblemCountsShowInTheirColor(t *testing.T) {
	e := editor.New("x.go", "abc\n", config.Default().ResolvedSettings(), nil)
	e.SetDiagnostics([]diag.Diag{{Row: 0, Start: 0, End: 1, Severity: diag.SevError}, {Row: 0, Start: 2, End: 3, Severity: diag.SevError}})
	item := diagnostics(e)

	if len(item.Parts) != 1 || item.Parts[0].Color != theme.ErrorFg || item.Parts[0].Action != nextErrorAction || strings.Contains(item.Text, icons.UI().Warnings) {
		t.Fatalf("parts %+v", item.Parts)
	}

	if item.HoverIcon != icons.UI().Jump {
		t.Fatal("hovering the counts should hint that clicking jumps")
	}

	if !strings.HasSuffix(item.Text, " 1/2") {
		t.Fatalf("cursor on the first error should read 1/2, got %q", item.Text)
	}
}

func TestHoveringPathOrBranchKeepsNamesInPlace(t *testing.T) {
	e := editor.New("x.go", "a\n", config.Default().ResolvedSettings(), nil)

	for name, item := range map[string]segment{"file": file(e, "x.go", "", ""), "branch": branch("main", 0, 0, 0)} {
		var bar bar
		sources := map[string]source{name: func() segment { return item }}
		layout := config.StatusBar{Left: []string{name}}

		if line := bar.View(width, layout, sources); strings.Contains(line, icons.UI().Copy) {
			t.Fatalf("%s: copy icon before hovering", name)
		}

		bar.Hover(padding + 2)
		line := bar.View(width, layout, sources)

		if strings.TrimSpace(ansi.Strip(line)) != item.Text || bar.ActionAt(padding+2) != item.Action {
			t.Fatalf("%s: hover should preserve the clickable name: %q", name, line)
		}
	}
}

func TestSegmentsAreSeparatedAndClicksStillLandOnTheRightOne(t *testing.T) {
	var bar bar
	sources := map[string]source{
		"a": func() segment { return button("aaa", "first", theme.StatusMuted) },
		"b": func() segment { return button("bbb", "second", theme.StatusMuted) },
	}

	line := ansi.Strip(bar.View(width, config.StatusBar{Left: []string{"a", "b"}}, sources))

	if strings.Count(line, icons.UI().Separator) != 1 {
		t.Fatalf("want one separator between two segments: %q", line)
	}

	if got := bar.ActionAt(len([]rune(line[:strings.Index(line, "bbb")]))); got != "second" {
		t.Fatalf("click on bbb ran %q", got)
	}
}

func TestBranchShowsOnlyNonZeroCounts(t *testing.T) {
	ui := icons.UI()
	cases := map[string][4]int{
		"main": {0, 0, 0},
		"main " + ui.Ahead + " 2 " + ui.ChangesSeparator + " 4 changed files": {2, 0, 4},
		"main " + ui.ChangesSeparator + " 1 changed file":                     {0, 0, 1},
		"main " + ui.Behind + " 1":                                            {0, 1, 0},
	}

	for want, c := range cases {
		if got := branch("main", c[0], c[1], c[2]).Text; got != icons.Label(ui.Branch, want) {
			t.Errorf("got %q, want %q", got, icons.Label(ui.Branch, want))
		}
	}
}

func TestHoverUnderlinesOnlyTheName(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(termenv.Ascii)
	body := branch("main", 2, 0, 4).body(0, noHover, true)

	if !strings.Contains(body, "\x1b[4") && !strings.Contains(body, ";4m") && !strings.Contains(body, ";4;") {
		t.Fatal("the name should be underlined")
	}

	for _, text := range []string{icons.UI().Ahead, "changed files"} {
		if underlined(body, strings.Index(body, text)) {
			t.Errorf("%q should not be underlined", text)
		}
	}
}

func underlined(s string, at int) bool {
	start := strings.LastIndex(s[:at], "\x1b[")

	if start < 0 {
		return false
	}

	params := s[start+2 : start+strings.Index(s[start:], "m")]

	return slices.Contains(strings.Split(params, ";"), "4")
}

func TestChangedFilesAreUncolouredWhileAheadKeepsItsColour(t *testing.T) {
	added, _ := theme.GitStatus("added")
	parts := branch("main", 1, 0, 3).Parts

	if last := parts[len(parts)-1]; last.Color != nil {
		t.Fatalf("changed files colour %v, want none", last.Color)
	}

	if ahead := parts[len(parts)-3]; ahead.Color != added.GetForeground() {
		t.Fatalf("ahead colour %v, want the added colour", ahead.Color)
	}
}

func TestHoveredServerShowsItsDotNotRawColourCodes(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(termenv.Ascii)
	layout := config.StatusBar{Right: []string{"lsp"}}
	sources := map[string]source{"lsp": func() segment { return server("gopls", icons.UI().Running, theme.Success) }}
	var bar bar
	width := 30
	bar.Hover(width - 2)
	line := ansi.Strip(bar.View(width, layout, sources))

	if !strings.Contains(line, "gopls "+icons.UI().Running) || strings.Contains(line, "[38") {
		t.Fatalf("hovered server item %q", line)
	}

	if _, clickable := bar.SpanOf(serverAction); !clickable {
		t.Fatal("the server item should be clickable")
	}
}

func TestErrorAndWarningCountsAreSeparateButtons(t *testing.T) {
	e := editor.New("x.go", "abc\n", config.Default().ResolvedSettings(), nil)
	e.SetDiagnostics([]diag.Diag{{Row: 0, Start: 0, End: 1, Severity: diag.SevError}, {Row: 0, Start: 2, End: 3, Severity: diag.SevWarning}})
	var bar bar
	line := ansi.Strip(bar.View(40, config.StatusBar{Left: []string{"diagnostics"}}, map[string]source{"diagnostics": func() segment { return diagnostics(e) }}))

	for glyph, want := range map[string]string{icons.UI().Errors: nextErrorAction, icons.UI().Warnings: nextWarningAction} {
		x := len([]rune(line[:strings.Index(line, glyph)]))

		if got := bar.ActionAt(x); got != want {
			t.Errorf("clicking %q runs %q, want %q", glyph, got, want)
		}
	}
}

func TestProblemPositionKeepsItsWidthAsItCounts(t *testing.T) {
	if got := problemCount(1, 12); got != "01/12" {
		t.Fatalf("%q", got)
	}

	if got := problemCount(0, 12); got != "12" {
		t.Fatalf("%q", got)
	}
}

func TestHoveringTheServerUnderlinesOnlyItsLabel(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(termenv.Ascii)
	body := server("", icons.UI().Running, theme.Success).body(0, noHover, true)

	if !underlined(body, strings.Index(body, "P")) {
		t.Fatal("the LSP label should be underlined")
	}

	if dot := strings.Index(body, icons.UI().Running); underlined(body, dot) || underlined(body, dot-1) {
		t.Fatalf("the dot and the space before it should not be underlined: %q", body)
	}
}

func TestHoveringACopyableItemSwapsItsIconForCopy(t *testing.T) {
	item := copyable("AB", []part{{Text: "main", Link: true}}, copyBranchAction)
	copyIcon := strings.Repeat("C", lipgloss.Width("AB"))
	item.Parts[0].Hovered = copyIcon + " "

	if body := ansi.Strip(item.body(0, noHover, false)); !strings.HasPrefix(body, "AB ") {
		t.Fatalf("resting item %q", body)
	}

	if body := ansi.Strip(item.body(0, 0, true)); !strings.HasPrefix(body, copyIcon+" main") {
		t.Fatalf("hovered item %q should show the copy icon", body)
	}

	if got := copyable("AB", nil, copyBranchAction).Parts[0].Hovered; got != icons.UI().Copy+" " {
		t.Fatalf("copyable items should swap to the copy icon, got %q", got)
	}
}

func TestOnlyTheBranchNameCopiesNotItsCounts(t *testing.T) {
	item := branch("main", 0, 0, 3)
	counts := lipgloss.Width(item.Text) - 1

	if item.render(0, padding+counts) != item.render(0, noHover) || len(item.clickables(0)) != 1 || item.clickables(0)[0].span.Contains(padding+counts) {
		t.Fatal("the counts should neither underline the branch nor copy it")
	}

	if clicks := item.clickables(0); !clicks[0].span.Contains(padding + lipgloss.Width(icons.UI().Branch) + 1) {
		t.Fatal("the branch name should still copy it")
	}
}
