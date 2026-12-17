package statusbar

import (
	"slices"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"tie/config"
	"tie/internal/core/diag"
	"tie/internal/feature/editor"
	"tie/internal/ui/icons"
)

var crowded = config.StatusBar{
	Left:  []string{"file", "cursor", "diagnostics", "message"},
	Right: []string{"gitBranch", "language", "lsp"},
	Drop:  []string{"message", "language", "lsp", "cursor", "gitBranch", "file", "diagnostics"},
}

func crowdedSources() map[string]source {
	e := editor.New("/repo/internal/statusbar/segments.go", "abc\n", config.Default().ResolvedSettings(), nil)
	e.SetDiagnostics([]diag.Diag{{Row: 0, Start: 0, End: 1, Severity: diag.SevError}})

	return map[string]source{
		"file":        func() segment { return file(e, "internal/statusbar/segments.go", "", "") },
		"cursor":      func() segment { return plain("Ln 93, Col 37") },
		"diagnostics": func() segment { return diagnostics(e) },
		"message":     func() segment { return message("gopls installed and started for this workspace") },
		"gitBranch":   func() segment { return branch("feature/footer-that-fits-any-width", 2, 0, 4) },
		"language":    func() segment { return plain("Go") },
		"lsp":         func() segment { return plain("gopls ●") },
	}
}

func footerAt(width int) string {
	var bar bar

	return ansi.Strip(bar.View(width, crowded, crowdedSources()))
}

func TestWideFooterShowsEverythingWhole(t *testing.T) {
	line := footerAt(220)

	for _, want := range []string{"internal/statusbar/segments.go", "Ln 93, Col 37", "gopls installed and started for this workspace", "feature/footer-that-fits-any-width", "Go", "gopls ●"} {
		if !strings.Contains(line, want) {
			t.Errorf("missing %q in %q", want, line)
		}
	}
}

func TestFooterAlwaysFitsAndGivesWayInDropOrder(t *testing.T) {
	cases := []struct {
		width         int
		shown, hidden []string
	}{
		{154, []string{"internal/statusbar/segments.go", "Ln 93, Col 37", "gopls installed an", "feature/footer-that-fits-any-width ↑ 2 > 4 changed files", " Go ", "gopls ●"}, nil},
		{128, []string{"internal/statusbar/segments.go", "Ln 93, Col 37", "feature/footer-that-fits-any-width ↑ 2 > 4 changed files", "gopls ●"}, []string{"gopls installed", " Go "}},
		{80, []string{"internal/statusbar/segments.go", icons.UI().Errors + " 1", "feature/footer", "…"}, []string{"Ln 93", "gopls ●"}},
		{60, []string{"internal/statusbar/segments.go", icons.UI().Errors + " 1", "feature"}, nil},
		{40, []string{"segments.go", icons.UI().Errors + " 1"}, []string{"feature"}},
		{25, []string{"segments.go"}, nil},
	}

	for _, c := range cases {
		line := footerAt(c.width)

		if got := lipgloss.Width(line); got != c.width {
			t.Errorf("%d cols: footer is %d wide: %q", c.width, got, line)
		}

		for _, want := range c.shown {
			if !strings.Contains(line, want) {
				t.Errorf("%d cols: missing %q in %q", c.width, want, line)
			}
		}

		for _, gone := range c.hidden {
			if strings.Contains(line, gone) {
				t.Errorf("%d cols: %q should have given way in %q", c.width, gone, line)
			}
		}
	}
}

func TestNoDividerDanglesAtTheEdges(t *testing.T) {
	for _, width := range []int{120, 80, 50, 30} {
		line, sep := strings.TrimSpace(footerAt(width)), icons.UI().Separator

		if strings.HasPrefix(line, sep) || strings.HasSuffix(line, sep) || strings.Contains(line, sep+"  ") || strings.Contains(line, "  "+sep) {
			t.Errorf("%d cols: divider at an edge: %q", width, line)
		}
	}
}

func TestPathShortensButTheFileNameStays(t *testing.T) {
	e := editor.New("/repo/a/b/c/d.go", "x\n", config.Default().ResolvedSettings(), nil)
	sources := map[string]source{"file": func() segment { return file(e, "a/b/c/d.go", "", "") }}
	layout := config.StatusBar{Left: []string{"file"}, Drop: []string{"file"}}
	var forms []string

	for width := 30; width >= 4; width-- {
		var bar bar
		form := strings.TrimSpace(ansi.Strip(bar.View(width, layout, sources)))

		if len(forms) == 0 || forms[len(forms)-1] != form {
			forms = append(forms, form)
		}
	}

	want := []string{"a/b/c/d.go", "a/…/d.go", "d.go"}

	if len(forms) < len(want) || !slices.Equal(forms[:len(want)], want) || !strings.HasPrefix(forms[len(forms)-1], "d") {
		t.Fatalf("forms %q, want %q then cut only at the screen edge", forms, want)
	}
}

func TestSymbolNamesTheScopeAroundTheCursor(t *testing.T) {
	e := editor.New("/repo/a.go", "a\nb\nc\n", config.Default().ResolvedSettings(), nil)
	e.SetScopes([]editor.Scope{{Name: "spawnPingWorker", FirstRow: 1, LastRow: 2}})

	if got := symbol(e).Text; got != "" {
		t.Fatalf("outside any scope: %q", got)
	}

	e.Buf.Cursor.Row = 1

	if got := symbol(e).Text; got != icons.Label(icons.UI().Symbol, "spawnPingWorker") {
		t.Fatalf("inside: %q", got)
	}
}

func TestAHoveredLinkFollowsTheFileAndShortensFirst(t *testing.T) {
	e := editor.New("/repo/docs/guide.md", "x\n", config.Default().ResolvedSettings(), nil)
	link := "https://example.com/some/long/page"
	sources := map[string]source{"file": func() segment { return file(e, "docs/guide.md", "↗", link) }}
	layout := config.StatusBar{Left: []string{"file"}, Drop: []string{"file"}}
	wide := strings.TrimSpace(ansi.Strip((&bar{}).View(80, layout, sources)))

	if !strings.HasSuffix(wide, "docs/guide.md › ↗ "+link) {
		t.Fatalf("wide bar %q, want the file then the link", wide)
	}

	narrow := strings.TrimSpace(ansi.Strip((&bar{}).View(40, layout, sources)))

	if !strings.Contains(narrow, "docs/guide.md › ↗ https://") || !strings.HasSuffix(narrow, "…") {
		t.Fatalf("narrow bar %q, want the link cut before the path", narrow)
	}
}

func TestCenterItemsSitInTheMiddleOfTheFooter(t *testing.T) {
	layout := config.StatusBar{Left: []string{"file"}, Center: []string{"media"}, Right: []string{"branch"}}
	sources := map[string]source{
		"file":   func() segment { return plain("photo.png") },
		"media":  func() segment { return message("1200 × 800 · 2.1 MB") },
		"branch": func() segment { return plain("main") },
	}

	var bar bar
	line := ansi.Strip(bar.View(80, layout, sources))
	facts := "1200 × 800 · 2.1 MB"
	start := lipgloss.Width(line[:strings.Index(line, facts)])

	if middle := start + lipgloss.Width(facts)/2; middle < 38 || middle > 42 {
		t.Fatalf("media facts centre at %d, want about 40: %q", middle, line)
	}

	if got := lipgloss.Width(line); got != 80 {
		t.Fatalf("footer is %d wide", got)
	}
}
