package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"tie/config"
	"tie/internal/buffer"
	"tie/internal/editor"
	"tie/internal/langserver"
	"tie/internal/lsp"
)

func suggest(m *Model, labels ...string) {
	items := make([]lsp.CompletionItem, len(labels))
	for i, l := range labels {
		items[i] = lsp.CompletionItem{Label: l, Kind: "field", Insert: l}
	}
	m.applyLSPEffect(langserver.Effect{Completions: &langserver.Completions{Path: m.activeEditor().Path, Items: items}})
}

func afterFoo(t *testing.T) *Model {
	t.Helper()
	m := openA(t)
	m.activeEditor().GoTo(buffer.Pos{Col: len("hello foo")})
	suggest(m, "bar", "foobar", "football")
	return m
}

func TestChoosingASuggestionReplacesTheTypedPrefix(t *testing.T) {
	m := afterFoo(t)
	if view := ansi.Strip(m.View()); !strings.Contains(view, "foobar") || strings.Count(view, "field") != 2 {
		t.Fatalf("popup should list the matches only:\n%s", view)
	}
	m.Update(key(tea.KeyDown))
	m.Update(key(tea.KeyEnter))
	e := m.activeEditor()
	if line := string(e.Buf.Lines[0]); line != "hello football" || !e.Buf.Dirty || m.completion != nil {
		t.Fatalf("line %q dirty %v open %v", line, e.Buf.Dirty, m.completion != nil)
	}
}

func TestTypingNarrowsAndEscOrASpaceCloses(t *testing.T) {
	m := afterFoo(t)
	m.Update(key(tea.KeyRunes, 't'))
	if view := ansi.Strip(m.View()); !strings.Contains(view, "football") || strings.Contains(view, "foobar") {
		t.Fatalf("typing t should narrow to football:\n%s", view)
	}
	m.Update(key(tea.KeyEsc))
	if m.completion != nil || string(m.activeEditor().Buf.Lines[0]) != "hello foot" {
		t.Fatal("esc closes without changing the text")
	}
	m = afterFoo(t)
	m.Update(key(tea.KeySpace))
	if m.completion != nil {
		t.Fatal("leaving the word closes the list")
	}
}

func TestGoplsSuggestsAsYouType(t *testing.T) {
	if _, err := exec.LookPath("gopls"); err != nil || testing.Short() {
		t.Skip("gopls not installed")
	}
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module x\n\ngo 1.21\n"), 0o644)
	path := filepath.Join(dir, "main.go")
	os.WriteFile(path, []byte("package main\n\nimport \"fmt\"\n\nfunc main() {\n\t\n}\n"), 0o644)
	m := New(dir, &fakeClip{}, config.Default())
	defer m.Close()
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	drive(t, m, m.Open(path), func(msg tea.Msg) bool { _, ok := msg.(langserver.DiagnosticsMsg); return ok })
	m.activeEditor().GoTo(buffer.Pos{Row: 5, Col: 1})
	for _, r := range "fmt.Pr" {
		m.Update(key(tea.KeyRunes, r))
	}
	_, cmd := m.Update(key(tea.KeyRunes, 'i'))
	drive(t, m, cmd, func(msg tea.Msg) bool { _, ok := msg.(langserver.CompletionMsg); return ok && m.completion != nil })
	if !strings.Contains(ansi.Strip(m.View()), "Println") {
		t.Fatalf("gopls should offer Println:\n%s", ansi.Strip(m.View()))
	}
	m.Update(key(tea.KeyTab))
	if line := strings.TrimSpace(string(m.activeEditor().Buf.Lines[5])); !strings.HasPrefix(line, "fmt.Print") {
		t.Fatalf("accepted line %q", line)
	}
}

func TestSnippetFillsTheCallAndTabWalksItsPlaceholders(t *testing.T) {
	m := openA(t)
	e := m.activeEditor()
	e.GoTo(buffer.Pos{Col: len("hello foo")})
	items := []lsp.CompletionItem{{Label: "foobar", Kind: "method", Insert: "foobar(${1:n})", Snippet: true}}
	m.applyLSPEffect(langserver.Effect{Completions: &langserver.Completions{Path: e.Path, Items: items}})
	m.Update(key(tea.KeyEnter))
	if line, selected := string(e.Buf.Lines[0]), e.Buf.SelectedText(); line != "hello foobar(n)" || selected != "n" {
		t.Fatalf("line %q selected %q", line, selected)
	}
	m.Update(key(tea.KeyRunes, 'x'))
	m.Update(key(tea.KeyTab))
	if line, cursor := string(e.Buf.Lines[0]), e.Buf.Cursor.Col; line != "hello foobar(x)" || cursor != len(line) {
		t.Fatalf("line %q cursor %d", line, cursor)
	}
	m.Update(key(tea.KeyTab))
	if line := string(e.Buf.Lines[0]); line == "hello foobar(x)" {
		t.Fatal("once the snippet is done, tab is an ordinary tab again")
	}
}

func TestResolvedSuggestionLandsOnlyIfNothingChangedMeanwhile(t *testing.T) {
	for _, typedMeanwhile := range []bool{false, true} {
		m := openA(t)
		e := m.activeEditor()
		e.GoTo(buffer.Pos{Col: len("hello foo")})
		m.pendingAccept = pendingAccept{path: e.Path, label: "foobar", start: buffer.Pos{Col: len("hello ")}, version: e.Buf.Version}
		if typedMeanwhile {
			m.Update(key(tea.KeyRunes, 'z'))
		}
		resolved := lsp.CompletionItem{Label: "foobar", Insert: "foobar(${1:n})", Snippet: true}
		m.applyLSPEffect(langserver.Effect{Resolved: &langserver.Resolved{Path: e.Path, Item: resolved}})
		got, want := string(e.Buf.Lines[0]), "hello foobar(n)"
		if typedMeanwhile {
			want = "hello fooz"
		}
		if got != want {
			t.Fatalf("typed meanwhile %v: line %q, want %q", typedMeanwhile, got, want)
		}
	}
}

func TestServerRangeDecidesWhatTheSuggestionReplaces(t *testing.T) {
	m := openA(t)
	e := m.activeEditor()
	e.GoTo(buffer.Pos{Col: len("hello foo")})
	items := []lsp.CompletionItem{{Label: "foobar", Insert: "_foobar", From: &lsp.Position{Line: 0, Character: len("hello")}}}
	m.applyLSPEffect(langserver.Effect{Completions: &langserver.Completions{Path: e.Path, Items: items}})
	m.Update(key(tea.KeyEnter))
	if line := string(e.Buf.Lines[0]); line != "hello_foobar" {
		t.Fatalf("line %q", line)
	}
}

func TestHighlightedSuggestionIsDescribedBesideTheList(t *testing.T) {
	m := openA(t)
	e := m.activeEditor()
	e.GoTo(buffer.Pos{Col: len("hello foo")})
	items := []lsp.CompletionItem{{Label: "foobar", Kind: "method", Insert: "foobar", Detail: "foobar(): string"}, {Label: "football", Kind: "field", Insert: "football"}}
	m.applyLSPEffect(langserver.Effect{Completions: &langserver.Completions{Path: e.Path, Items: items}})
	if view := ansi.Strip(m.View()); !strings.Contains(view, "foobar(): string") {
		t.Fatalf("the highlighted item's signature should show:\n%s", view)
	}
	m.Update(key(tea.KeyDown))
	described := lsp.CompletionItem{Label: "football", Kind: "field", Insert: "football", Detail: "football: game"}
	m.applyLSPEffect(langserver.Effect{Resolved: &langserver.Resolved{Path: e.Path, Item: described}})
	if view := ansi.Strip(m.View()); !strings.Contains(view, "football: game") || strings.Contains(view, "foobar(): string") {
		t.Fatalf("details follow the highlight and fill in when they arrive:\n%s", view)
	}
}

func TestAReplyForAnotherSuggestionIsNotInserted(t *testing.T) {
	m := openA(t)
	e := m.activeEditor()
	e.GoTo(buffer.Pos{Col: len("hello foo")})
	m.pendingAccept = pendingAccept{path: e.Path, label: "football", start: buffer.Pos{Col: len("hello ")}, version: e.Buf.Version}
	m.applyLSPEffect(langserver.Effect{Resolved: &langserver.Resolved{Path: e.Path, Item: lsp.CompletionItem{Label: "foobar", Insert: "foobar"}}})
	m.applyLSPEffect(langserver.Effect{Resolved: &langserver.Resolved{Path: e.Path, Item: lsp.CompletionItem{Label: "football", Insert: "football"}}})
	if line := string(e.Buf.Lines[0]); line != "hello football" {
		t.Fatalf("line %q", line)
	}
}

func TestShortDetailsByDefaultAndCtrlSpaceShowsAllTheDocs(t *testing.T) {
	m := openA(t)
	e := m.activeEditor()
	e.GoTo(buffer.Pos{Col: len("hello foo")})
	items := []lsp.CompletionItem{{Label: "foobar", Kind: "method", Insert: "foobar", Detail: "foobar(): string", Documentation: "Makes a foobar.\n\nMore detail here."}}
	m.applyLSPEffect(langserver.Effect{Completions: &langserver.Completions{Path: e.Path, Items: items}})
	if view := ansi.Strip(m.View()); !strings.Contains(view, "foobar(): string") || !strings.Contains(view, "Makes a foobar.") || strings.Contains(view, "More detail") {
		t.Fatalf("signature and the docs' opening at first:\n%s", view)
	}
	m.Update(key(tea.KeyCtrlAt))
	if view := ansi.Strip(m.View()); !strings.Contains(view, "More detail here.") || m.completion == nil {
		t.Fatalf("ctrl+space shows the docs and keeps the list open:\n%s", view)
	}
}

func TestPromiseSnippetExpandsToTheWholeBlock(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.ts")
	os.WriteFile(path, []byte("Promi\n"), 0o644)
	m := New(dir, &fakeClip{}, config.Default())
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 20})
	m.Open(path)
	e := m.activeEditor()
	e.GoTo(buffer.Pos{Col: len("Promi")})
	m.applyLSPEffect(langserver.Effect{Completions: &langserver.Completions{Path: e.Path}})
	if !strings.Contains(ansi.Strip(m.View()), "Promise  snippet") {
		t.Fatalf("snippet should be offered:\n%s", ansi.Strip(m.View()))
	}
	m.Update(key(tea.KeyEnter))
	if got := e.Buf.String(); !strings.HasPrefix(got, "new Promise((resolve, reject) => {\n\t\n})") || e.Buf.SelectedText() != "resolve" {
		t.Fatalf("text %q selected %q", got, e.Buf.SelectedText())
	}
}

func TestTrySnippetKeepsTheLinesIndentation(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.ts")
	os.WriteFile(path, []byte("  try\n"), 0o644)
	m := New(dir, &fakeClip{}, config.Default())
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 20})
	m.Open(path)
	e := m.activeEditor()
	e.GoTo(buffer.Pos{Col: len("  try")})
	m.applyLSPEffect(langserver.Effect{Completions: &langserver.Completions{Path: e.Path}})
	m.Update(key(tea.KeyEnter))
	want := "  try {\n  \t\n  } catch (error) {\n  \t\n  } finally {\n  \t\n  }\n"
	if got := e.Buf.String(); got != want {
		t.Fatalf("got %q", got)
	}
}

func TestSaveFormatsGoWithGoplsThenWrites(t *testing.T) {
	if _, err := exec.LookPath("gopls"); err != nil || testing.Short() {
		t.Skip("gopls not installed")
	}
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module x\n\ngo 1.21\n"), 0o644)
	path := filepath.Join(dir, "main.go")
	os.WriteFile(path, []byte("package main\n\nfunc main() {\n}\n"), 0o644)
	m := New(dir, &fakeClip{}, config.Default())
	defer m.Close()
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	drive(t, m, m.Open(path), func(msg tea.Msg) bool { _, ok := msg.(langserver.DiagnosticsMsg); return ok })
	m.activeEditor().GoTo(buffer.Pos{Row: 2, Col: 13})
	for _, r := range "\nx:=1;_=x" {
		if r == '\n' {
			m.Update(key(tea.KeyEnter))
			continue
		}
		m.Update(key(tea.KeyRunes, r))
	}
	_, cmd := m.Update(key(tea.KeyCtrlS))
	want := "package main\n\nfunc main() {\n\tx := 1\n\t_ = x\n}\n"
	drive(t, m, cmd, func(tea.Msg) bool { b, _ := os.ReadFile(path); return string(b) == want })
	if m.activeEditor().Buf.Dirty || m.activeEditor().Buf.String() != want {
		t.Fatalf("buffer %q", m.activeEditor().Buf.String())
	}
}

func TestPressingEnterFormatsTheFinishedLineInC(t *testing.T) {
	if _, err := exec.LookPath("clangd"); err != nil || testing.Short() {
		t.Skip("clangd not installed")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "a.c")
	os.WriteFile(path, []byte("int main() {\nint x=1;\n}\n"), 0o644)
	m := New(dir, &fakeClip{}, config.Default())
	defer m.Close()
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	drive(t, m, m.Open(path), func(msg tea.Msg) bool { _, ok := msg.(langserver.DiagnosticsMsg); return ok })
	m.activeEditor().GoTo(buffer.Pos{Row: 1, Col: 8})
	_, cmd := m.Update(key(tea.KeyEnter))
	drive(t, m, cmd, func(msg tea.Msg) bool { _, ok := msg.(langserver.FormattedMsg); return ok })
	if got := m.activeEditor().Buf.String(); got != "int main() {\n  int x = 1;\n  \n}\n" {
		t.Fatalf("got %q", got)
	}
	if m.activeEditor().Buf.Cursor != (buffer.Pos{Row: 2, Col: 2}) {
		t.Fatalf("cursor %v", m.activeEditor().Buf.Cursor)
	}
}

func TestTypingTheStartOfASnippetShowsTheRestDimmedAndTabTakesIt(t *testing.T) {
	m, dir, _ := setup(t)
	path := filepath.Join(dir, "loop.ts")
	os.WriteFile(path, []byte("\n"), 0o644)
	m.Open(path)
	for _, r := range "for (" {
		m.Update(key(tea.KeyRunes, r))
	}
	if !strings.Contains(ansi.Strip(m.View()), "for (let index = 0; index") {
		t.Fatalf("no suggestion:\n%s", ansi.Strip(m.View()))
	}
	m.Update(key(tea.KeyTab))
	e := m.activeEditor()
	if got := e.Buf.String(); got != "for (let index = 0; index < array.length; index++) {\n\tconst element = array[index];\n\t\n}\n" {
		t.Fatalf("got %q", got)
	}
	if got := e.Buf.SelectedText(); got != "index" {
		t.Fatalf("first placeholder selected, got %q", got)
	}
	e.Buf.Insert("i")
	m.Update(key(tea.KeyTab))
	if got := e.Buf.String(); got != "for (let i = 0; i < array.length; i++) {\n\tconst element = array[i];\n\t\n}\n" || e.Buf.SelectedText() != "array" {
		t.Fatalf("tab copies the name to every place it repeats: %q selected %q", got, e.Buf.SelectedText())
	}
}

func TestTheSuggestionGoesAwayWhenTypingLeavesTheSnippet(t *testing.T) {
	m, dir, _ := setup(t)
	path := filepath.Join(dir, "loop.ts")
	os.WriteFile(path, []byte("\n"), 0o644)
	m.Open(path)
	for _, r := range "for (x" {
		m.Update(key(tea.KeyRunes, r))
	}
	if strings.Contains(ansi.Strip(m.View()), "i++") {
		t.Fatal("suggestion should be gone")
	}
	m.Update(key(tea.KeyTab))
	if got := m.activeEditor().Buf.Lines[0]; string(got) != "for (x\t" && string(got) != "for (x    " {
		t.Fatalf("tab indents as usual, got %q", string(got))
	}
}

func TestMembersAfterADotComeWithoutSnippetsAndSnippetsOtherwiseFollowTheServer(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.ts")
	os.WriteFile(path, []byte("xs.\nfi\n"), 0o644)
	m := New(dir, &fakeClip{}, config.Default())
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 20})
	m.Open(path)
	e := m.activeEditor()
	server := []lsp.CompletionItem{{Label: "filter", Kind: "method", Detail: "(method) Array.filter()"}}
	e.GoTo(buffer.Pos{Col: 3})
	m.applyLSPEffect(langserver.Effect{Completions: &langserver.Completions{Path: e.Path, Items: server}})
	if m.completion == nil || m.completion.Chosen().Label != "filter" || strings.Contains(ansi.Strip(m.View()), "snippet") {
		t.Fatalf("after a dot only members:\n%s", ansi.Strip(m.View()))
	}
	if !strings.Contains(ansi.Strip(m.View()), "(method) Array.filter()") {
		t.Fatal("the chosen member is described")
	}
	m.completion = nil
	e.GoTo(buffer.Pos{Row: 1, Col: 2})
	m.applyLSPEffect(langserver.Effect{Completions: &langserver.Completions{Path: e.Path, Items: server}})
	if m.completion.Chosen().Label != "filter" || !strings.Contains(ansi.Strip(m.View()), "snippet") {
		t.Fatalf("server items first, snippets after:\n%s", ansi.Strip(m.View()))
	}
}

func TestALateListForAWordAlreadyLeftIsIgnored(t *testing.T) {
	m, dir, _ := setup(t)
	path := filepath.Join(dir, "loop.ts")
	os.WriteFile(path, []byte("\n"), 0o644)
	m.Open(path)
	for _, r := range "for (" {
		m.Update(key(tea.KeyRunes, r))
	}
	e := m.activeEditor()
	m.applyLSPEffect(langserver.Effect{Completions: &langserver.Completions{Path: e.Path, Items: []lsp.CompletionItem{{Label: "for", Kind: "keyword"}}}})
	if m.completion != nil || !strings.Contains(ansi.Strip(m.View()), "for (let index") {
		t.Fatalf("the late list must not replace the suggestion:\n%s", ansi.Strip(m.View()))
	}
}

func TestTheChosenItemIsPreviewedDimmedAfterTheCursor(t *testing.T) {
	m, dir, _ := setup(t)
	path := filepath.Join(dir, "a.ts")
	os.WriteFile(path, []byte("xs.fi\n"), 0o644)
	m.Open(path)
	e := m.activeEditor()
	e.GoTo(buffer.Pos{Col: 5})
	m.applyLSPEffect(langserver.Effect{Completions: &langserver.Completions{Path: e.Path, Items: []lsp.CompletionItem{{Label: "filter", Kind: "method", Insert: "filter"}}}})
	if !strings.Contains(ansi.Strip(m.View()), "xs.filter") {
		t.Fatalf("no preview:\n%s", ansi.Strip(m.View()))
	}
	m.Update(key(tea.KeyEsc))
	if strings.Contains(ansi.Strip(m.View()), "xs.filter") {
		t.Fatal("closing the list drops the preview")
	}
}

func TestASnippetSuggestionKeepsTheListAwayUntilTypingLeavesIt(t *testing.T) {
	m, dir, _ := setup(t)
	path := filepath.Join(dir, "loop.ts")
	os.WriteFile(path, []byte("\n"), 0o644)
	m.Open(path)
	e := m.activeEditor()
	for _, r := range "fo" {
		m.Update(key(tea.KeyRunes, r))
	}
	if strings.Contains(ansi.Strip(m.View()), "for (let") {
		t.Fatal("a bare word belongs to the list, not a dimmed snippet")
	}
	for _, r := range "r (l" {
		m.Update(key(tea.KeyRunes, r))
	}
	m.applyLSPEffect(langserver.Effect{Completions: &langserver.Completions{Path: e.Path, Items: []lsp.CompletionItem{{Label: "let", Kind: "keyword", Insert: "let"}}}})
	if m.completion != nil || !strings.Contains(ansi.Strip(m.View()), "for (let index") {
		t.Fatalf("the snippet keeps its place:\n%s", ansi.Strip(m.View()))
	}
}

func TestASnippetMatchesTheEndOfTheLineNotJustAllOfIt(t *testing.T) {
	m, dir, _ := setup(t)
	path := filepath.Join(dir, "p.ts")
	os.WriteFile(path, []byte("\n"), 0o644)
	m.Open(path)
	for _, r := range "const all = Promise.all(" {
		m.Update(key(tea.KeyRunes, r))
	}
	if !strings.Contains(ansi.Strip(m.View()), "Promise.all(value)") {
		t.Fatalf("no suggestion:\n%s", ansi.Strip(m.View()))
	}
	m.Update(key(tea.KeyTab))
	e := m.activeEditor()
	if got := string(e.Buf.Lines[0]); got != "const all = Promise.all(value)" || e.Buf.SelectedText() != "value" {
		t.Fatalf("got %q selected %q", got, e.Buf.SelectedText())
	}
}

func TestTheListOpensByItselfOnlyForMembers(t *testing.T) {
	e := editor.New("a.ts", "xs.\nco\n", config.Default().Settings, nil)
	typed := func(row, col int, r rune) bool {
		e.GoTo(buffer.Pos{Row: row, Col: col})
		return startsCompletion(e, key(tea.KeyRunes, r))
	}
	if !typed(0, 3, 'f') || !typed(0, 2, '.') {
		t.Fatal("a dot and a word after it ask for members")
	}
	if typed(1, 2, 'n') || typed(1, 2, ' ') {
		t.Fatal("a plain word does not open the list")
	}
}

func TestAWordThatIsASnippetPrefixShowsTheSnippet(t *testing.T) {
	m, dir, _ := setup(t)
	path := filepath.Join(dir, "t.ts")
	os.WriteFile(path, []byte("\n"), 0o644)
	m.Open(path)
	for _, r := range "tr" {
		m.Update(key(tea.KeyRunes, r))
	}
	if strings.Contains(ansi.Strip(m.View()), "try {") {
		t.Fatal("only a whole prefix suggests")
	}
	m.Update(key(tea.KeyRunes, 'y'))
	if !strings.Contains(ansi.Strip(m.View()), "try {") {
		t.Fatalf("no suggestion:\n%s", ansi.Strip(m.View()))
	}
	m.Update(key(tea.KeyTab))
	if got := m.activeEditor().Buf.String(); !strings.HasPrefix(got, "try {\n\t\n} catch (error) {") {
		t.Fatalf("got %q", got)
	}
}
