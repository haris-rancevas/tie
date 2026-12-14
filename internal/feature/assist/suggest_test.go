package assist

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"tie/config"
	"tie/internal/core/buffer"
	"tie/internal/core/lsp"
	"tie/internal/feature/editor"
	"tie/internal/ui"
)

const suggestionWidth, suggestionHeight = 100, 20

func suggestionsFor(t *testing.T, name, text string) (*Model, *editor.Model) {
	t.Helper()
	cfg := config.Default()
	e := editor.New(name, text, cfg.ResolvedSettings(), cfg.Keymap.Editor)
	e.SetSize(suggestionWidth, suggestionHeight)
	m := New(t.TempDir(), cfg, func() *editor.Model { return e })
	t.Cleanup(m.Close)
	m.SetArea(ui.Area{W: suggestionWidth, H: suggestionHeight}, 0, suggestionHeight)

	return m, e
}

func suggestionScreen(m *Model) string {
	return ansi.Strip(m.Overlay(m.activeEditor().View(true)))
}

func TestServerRangeDecidesWhatTheSuggestionReplaces(t *testing.T) {
	m, e := suggestionsFor(t, "a.txt", "hello foo")
	e.GoTo(e.Buf.End())
	items := []lsp.CompletionItem{{Label: "foobar", Insert: "_foobar", From: &lsp.Position{Line: 0, Character: len("hello")}}}
	m.Update(CompletionMsg{Path: e.Path, Items: items}, nil, e)
	m.Key(tea.KeyMsg{Type: tea.KeyEnter})

	if line := string(e.Buf.Lines[0]); line != "hello_foobar" {
		t.Fatalf("line %q", line)
	}
}

func TestHighlightedSuggestionIsDescribedBesideTheList(t *testing.T) {
	m, e := suggestionsFor(t, "a.txt", "hello foo")
	e.GoTo(e.Buf.End())
	items := []lsp.CompletionItem{{Label: "foobar", Kind: "method", Insert: "foobar", Detail: "foobar(): string"}, {Label: "football", Kind: "field", Insert: "football"}}
	m.Update(CompletionMsg{Path: e.Path, Items: items}, nil, e)

	if view := suggestionScreen(m); !strings.Contains(view, "foobar(): string") {
		t.Fatalf("the highlighted item's signature should show:\n%s", view)
	}

	m.Key(tea.KeyMsg{Type: tea.KeyDown})
	described := lsp.CompletionItem{Label: "football", Kind: "field", Insert: "football", Detail: "football: game"}
	m.Update(ResolvedMsg{Path: e.Path, Item: described}, nil, e)

	if view := suggestionScreen(m); strings.Count(view, "football: game") != 1 || strings.Count(view, "foobar(): string") != 1 {
		t.Fatalf("details follow the highlight and fill in when they arrive:\n%s", view)
	}
}

func TestTheDocsShowInFullBesideTheListAndCtrlSpaceHidesThem(t *testing.T) {
	m, e := suggestionsFor(t, "a.txt", "hello foo")
	e.GoTo(e.Buf.End())
	items := []lsp.CompletionItem{{Label: "foobar", Kind: "method", Insert: "foobar", Detail: "foobar(): string", Documentation: "Makes a foobar.\n\nMore detail here."}}
	m.Update(CompletionMsg{Path: e.Path, Items: items}, nil, e)

	if view := suggestionScreen(m); !strings.Contains(view, "Makes a foobar.") || !strings.Contains(view, "More detail here.") {
		t.Fatalf("all the docs at once:\n%s", view)
	}

	m.Key(tea.KeyMsg{Type: tea.KeyCtrlAt})

	if view := suggestionScreen(m); strings.Contains(view, "Makes a foobar.") || !m.Suggesting() {
		t.Fatalf("ctrl+space hides the docs and keeps the list open:\n%s", view)
	}
}

func TestPromiseSnippetExpandsToTheWholeBlock(t *testing.T) {
	m, e := suggestionsFor(t, "a.ts", "Promi\n")
	e.GoTo(buffer.Pos{Col: len("Promi")})
	m.Update(CompletionMsg{Path: e.Path}, nil, e)

	if !strings.Contains(suggestionScreen(m), "Promise  new Promise((resolve") {
		t.Fatalf("snippet should be offered:\n%s", suggestionScreen(m))
	}

	m.Key(tea.KeyMsg{Type: tea.KeyEnter})

	if got := e.Buf.String(); !strings.HasPrefix(got, "new Promise((resolve, reject) => {\n\t\n})") || e.Buf.SelectedText() != "resolve" {
		t.Fatalf("text %q selected %q", got, e.Buf.SelectedText())
	}
}

func TestTrySnippetKeepsTheLinesIndentation(t *testing.T) {
	m, e := suggestionsFor(t, "a.ts", "  try\n")
	e.GoTo(buffer.Pos{Col: len("  try")})
	m.Update(CompletionMsg{Path: e.Path}, nil, e)
	m.Key(tea.KeyMsg{Type: tea.KeyEnter})
	want := "  try {\n  \t\n  } catch (error) {\n  \t\n  } finally {\n  \t\n  }\n"

	if got := e.Buf.String(); got != want {
		t.Fatalf("got %q", got)
	}
}

func TestMembersAfterADotComeWithoutSnippetsAndSnippetsOtherwiseFollowTheServer(t *testing.T) {
	m, e := suggestionsFor(t, "a.ts", "xs.\nfi\n")
	server := []lsp.CompletionItem{{Label: "filter", Kind: "method", Detail: "(method) Array.filter()"}}
	e.GoTo(buffer.Pos{Col: 3})
	m.Update(CompletionMsg{Path: e.Path, Items: server}, nil, e)

	if !m.Suggesting() || !strings.Contains(suggestionScreen(m), "(method) Array.filter()") || strings.Contains(suggestionScreen(m), "filter((item)") {
		t.Fatalf("after a dot only members:\n%s", suggestionScreen(m))
	}

	m.Key(tea.KeyMsg{Type: tea.KeyEsc})
	e.GoTo(buffer.Pos{Row: 1, Col: 2})
	m.Update(CompletionMsg{Path: e.Path, Items: server}, nil, e)

	if !strings.Contains(suggestionScreen(m), "(method) Array.filter()") || !strings.Contains(suggestionScreen(m), "filter((item)") {
		t.Fatalf("server items first, snippets after:\n%s", suggestionScreen(m))
	}
}

func TestServerItemsJoinTheOpenListAheadOfLocalOnes(t *testing.T) {
	m, e := suggestionsFor(t, "a.ts", "const filtered = 1\nfil")
	m.cfg.Settings.SuggestFileWords = "always"
	e.GoTo(e.Buf.End())
	m.OpenSuggestions(e)
	m.Update(CompletionMsg{Path: e.Path, Items: []lsp.CompletionItem{{Label: "filterItems", Kind: "function", Insert: "filterItems"}}}, nil, e)
	view := suggestionScreen(m)

	if m.GhostText(e) != "terItems" || strings.Count(view, "filtered") != 2 {
		t.Fatalf("server first, the file's words still there:\n%s", view)
	}
}

func TestByDefaultTheFilesWordsOnlyStandInForTheServer(t *testing.T) {
	m, e := suggestionsFor(t, "a.ts", "const filtered = 1\nfil")
	e.GoTo(e.Buf.End())
	m.Update(CompletionMsg{Path: e.Path, Items: []lsp.CompletionItem{{Label: "filterItems", Kind: "function", Insert: "filterItems"}}}, nil, e)

	if view := suggestionScreen(m); strings.Count(view, "filtered") != 1 {
		t.Fatalf("the server answered, so no file words:\n%s", view)
	}

	m.Update(CompletionMsg{Path: e.Path}, nil, e)

	if view := suggestionScreen(m); strings.Count(view, "filtered") != 2 {
		t.Fatalf("the server had nothing, so the file's words:\n%s", view)
	}
}

func TestLargeFilesSuggestOnlyWordsNearTheCursor(t *testing.T) {
	content := "farawayword\n" + strings.Repeat("x\n", 30000) + "nearbyword\n"
	m, e := suggestionsFor(t, "notes.txt", content)
	m.cfg.Settings.SuggestFileWords = "always"
	e.GoTo(e.Buf.End())
	e.Buf.Insert("nea")
	m.OpenSuggestions(e)
	m.Key(tea.KeyMsg{Type: tea.KeyTab})

	if !strings.HasSuffix(e.Buf.String(), "\nnearbyword") {
		t.Fatal("expected Tab to complete the nearby word")
	}

	e.Buf.Insert("\nfar")
	m.OpenSuggestions(e)

	if m.Suggesting() {
		t.Fatal("a word thirty thousand lines away should not be scanned for")
	}
}
