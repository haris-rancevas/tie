package routing_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"tie/config"
	"tie/internal/app/internal/routing"
	"tie/internal/app/internal/testkit"
	"tie/internal/core/buffer"
	"tie/internal/core/lsp"
	"tie/internal/feature/assist"
)

func suggest(m *routing.Model, labels ...string) {
	items := make([]lsp.CompletionItem, len(labels))

	for i, l := range labels {
		items[i] = lsp.CompletionItem{Label: l, Kind: "field", Insert: l}
	}

	m.Update(assist.CompletionMsg{Path: m.Docs.Current().Path, Items: items})
}

func afterFoo(t *testing.T) *routing.Model {
	t.Helper()
	m := testkit.OpenA(t)
	m.Docs.Current().GoTo(buffer.Pos{Col: len("hello foo")})
	suggest(m, "bar", "foobar", "football")

	return m
}

func TestChoosingASuggestionReplacesTheTypedPrefix(t *testing.T) {
	m := afterFoo(t)

	if view := ansi.Strip(m.View()); !strings.Contains(view, "foobar") || strings.Count(view, "field") != 2 {
		t.Fatalf("popup should list the matches only:\n%s", view)
	}

	m.Update(testkit.Key(tea.KeyDown))
	m.Update(testkit.Key(tea.KeyEnter))
	e := m.Docs.Current()

	if line := string(e.Buf.Lines[0]); line != "hello football" || !e.Buf.Dirty || m.Docs.Assist.Suggesting() {
		t.Fatalf("line %q dirty %v open %v", line, e.Buf.Dirty, m.Docs.Assist.Suggesting())
	}
}

func TestTypingNarrowsAndEscOrASpaceCloses(t *testing.T) {
	m := afterFoo(t)
	m.Update(testkit.Key(tea.KeyRunes, 't'))

	if view := ansi.Strip(m.View()); !strings.Contains(view, "football") || strings.Contains(view, "foobar") {
		t.Fatalf("typing t should narrow to football:\n%s", view)
	}

	m.Update(testkit.Key(tea.KeyEsc))

	if m.Docs.Assist.Suggesting() || string(m.Docs.Current().Buf.Lines[0]) != "hello foot" {
		t.Fatal("esc closes without changing the text")
	}

	m = afterFoo(t)
	m.Update(testkit.Key(tea.KeySpace))

	if m.Docs.Assist.Suggesting() {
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
	m := routing.New(dir, &testkit.FakeClip{}, config.Default())
	defer m.Close()
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	testkit.Drive(t, m, m.Session.Open(path), func(msg tea.Msg) bool { _, ok := msg.(assist.DiagnosticsMsg); return ok })
	m.Docs.Current().GoTo(buffer.Pos{Row: 5, Col: 1})

	for _, r := range "fmt.Pr" {
		m.Update(testkit.Key(tea.KeyRunes, r))
	}

	_, cmd := m.Update(testkit.Key(tea.KeyRunes, 'i'))
	testkit.Drive(t, m, cmd, func(msg tea.Msg) bool { _, ok := msg.(assist.CompletionMsg); return ok && m.Docs.Assist.Suggesting() })

	if !strings.Contains(ansi.Strip(m.View()), "Println") {
		t.Fatalf("gopls should offer Println:\n%s", ansi.Strip(m.View()))
	}

	m.Update(testkit.Key(tea.KeyTab))

	if line := strings.TrimSpace(string(m.Docs.Current().Buf.Lines[5])); !strings.HasPrefix(line, "fmt.Print") {
		t.Fatalf("accepted line %q", line)
	}
}

func TestSnippetFillsTheCallAndTabWalksItsPlaceholders(t *testing.T) {
	m := testkit.OpenA(t)
	e := m.Docs.Current()
	e.GoTo(buffer.Pos{Col: len("hello foo")})
	items := []lsp.CompletionItem{{Label: "foobar", Kind: "method", Insert: "foobar(${1:n})", Snippet: true}}
	m.Update(assist.CompletionMsg{Path: e.Path, Items: items})
	m.Update(testkit.Key(tea.KeyEnter))

	if line, selected := string(e.Buf.Lines[0]), e.Buf.SelectedText(); line != "hello foobar(n)" || selected != "n" {
		t.Fatalf("line %q selected %q", line, selected)
	}

	m.Update(testkit.Key(tea.KeyRunes, 'x'))
	m.Update(testkit.Key(tea.KeyTab))

	if line, cursor := string(e.Buf.Lines[0]), e.Buf.Cursor.Col; line != "hello foobar(x)" || cursor != len(line) {
		t.Fatalf("line %q cursor %d", line, cursor)
	}

	m.Update(testkit.Key(tea.KeyTab))

	if line := string(e.Buf.Lines[0]); line == "hello foobar(x)" {
		t.Fatal("once the snippet is done, tab is an ordinary tab again")
	}
}

func TestTheListLinesUpWithTheWordBeingTyped(t *testing.T) {
	m := afterFoo(t)
	var word, label int

	for _, line := range strings.Split(ansi.Strip(m.View()), "\n") {
		if i := strings.Index(line, "hello foo"); i >= 0 {
			word = ansi.StringWidth(line[:i]) + len("hello ")
		}

		if i := strings.Index(line, "foobar"); i >= 0 && label == 0 {
			label = ansi.StringWidth(line[:i])
		}
	}

	if word == 0 || label != word {
		t.Fatalf("labels start at column %d, the word at %d:\n%s", label, word, ansi.Strip(m.View()))
	}
}

func TestDocsThatOnlyRepeatTheRowStayHidden(t *testing.T) {
	m := afterFoo(t)

	if view := ansi.Strip(m.View()); strings.Count(view, "🭽") != 1 {
		t.Fatalf("one box, the list:\n%s", view)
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
	m := routing.New(dir, &testkit.FakeClip{}, config.Default())
	defer m.Close()
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	testkit.Drive(t, m, m.Session.Open(path), func(msg tea.Msg) bool { _, ok := msg.(assist.DiagnosticsMsg); return ok })
	m.Docs.Current().GoTo(buffer.Pos{Row: 2, Col: 13})

	for _, r := range "\nx:=1;_=x" {
		if r == '\n' {
			m.Update(testkit.Key(tea.KeyEnter))
			continue
		}

		m.Update(testkit.Key(tea.KeyRunes, r))
	}

	_, cmd := m.Update(testkit.Key(tea.KeyCtrlS))
	want := "package main\n\nfunc main() {\n\tx := 1\n\t_ = x\n}\n"
	testkit.Drive(t, m, cmd, func(tea.Msg) bool { b, _ := os.ReadFile(path); return string(b) == want })

	if m.Docs.Current().Buf.Dirty || m.Docs.Current().Buf.String() != want {
		t.Fatalf("buffer %q", m.Docs.Current().Buf.String())
	}
}

func TestPressingEnterFormatsTheFinishedLineInC(t *testing.T) {
	if _, err := exec.LookPath("clangd"); err != nil || testing.Short() {
		t.Skip("clangd not installed")
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "a.c")
	os.WriteFile(path, []byte("int main() {\nint x=1;\n}\n"), 0o644)
	m := routing.New(dir, &testkit.FakeClip{}, config.Default())
	defer m.Close()
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	testkit.Drive(t, m, m.Session.Open(path), func(msg tea.Msg) bool { _, ok := msg.(assist.DiagnosticsMsg); return ok })
	m.Docs.Current().GoTo(buffer.Pos{Row: 1, Col: 8})
	_, cmd := m.Update(testkit.Key(tea.KeyEnter))
	testkit.Drive(t, m, cmd, func(msg tea.Msg) bool { _, ok := msg.(assist.FormattedMsg); return ok })

	if got := m.Docs.Current().Buf.String(); got != "int main() {\n  int x = 1;\n  \n}\n" {
		t.Fatalf("got %q", got)
	}

	if m.Docs.Current().Buf.Cursor != (buffer.Pos{Row: 2, Col: 2}) {
		t.Fatalf("cursor %v", m.Docs.Current().Buf.Cursor)
	}
}

func TestTheChosenItemIsPreviewedDimmedAfterTheCursor(t *testing.T) {
	m, dir, _ := testkit.Setup(t)
	path := filepath.Join(dir, "a.ts")
	os.WriteFile(path, []byte("xs.fi\n"), 0o644)
	m.Session.Open(path)
	e := m.Docs.Current()
	e.GoTo(buffer.Pos{Col: 5})
	m.Update(assist.CompletionMsg{Path: e.Path, Items: []lsp.CompletionItem{{Label: "filter", Kind: "method", Insert: "filter"}}})

	if !strings.Contains(ansi.Strip(m.View()), "xs.filter") {
		t.Fatalf("no preview:\n%s", ansi.Strip(m.View()))
	}

	m.Update(testkit.Key(tea.KeyEsc))

	if strings.Contains(ansi.Strip(m.View()), "xs.filter") {
		t.Fatal("closing the list drops the preview")
	}
}

func typeIn(t *testing.T, name, content, typed string) *routing.Model {
	t.Helper()
	m, dir, _ := testkit.Setup(t)
	path := filepath.Join(dir, name)
	os.WriteFile(path, []byte(content), 0o644)
	m.Session.Open(path)
	m.Docs.Current().GoTo(buffer.Pos{Row: strings.Count(content, "\n")})

	for _, r := range typed {
		m.Update(testkit.Key(tea.KeyRunes, r))
	}

	return m
}

func TestTypingAWordOpensTheListAndTabExpandsTheChosenSnippet(t *testing.T) {
	m := typeIn(t, "loop.ts", "\n", "for")

	if !m.Docs.Assist.Suggesting() || !strings.Contains(ansi.Strip(m.View()), "for (let index") {
		t.Fatalf("the list opens on a word with its snippet first:\n%s", ansi.Strip(m.View()))
	}

	m.Update(testkit.Key(tea.KeyTab))
	e := m.Docs.Current()

	if got := e.Buf.String(); got != "\nfor (let index = 0; index < array.length; index++) {\n\tconst element = array[index];\n\t\n}" || e.Buf.SelectedText() != "index" {
		t.Fatalf("got %q selected %q", got, e.Buf.SelectedText())
	}

	e.Buf.Insert("i")
	m.Update(testkit.Key(tea.KeyTab))

	if got := e.Buf.String(); !strings.Contains(got, "for (let i = 0; i < array.length; i++)") || e.Buf.SelectedText() != "array" {
		t.Fatalf("tab copies the name to every place it repeats: %q selected %q", got, e.Buf.SelectedText())
	}
}

func TestWordsFromTheFileAreSuggestedWithoutALanguageServer(t *testing.T) {
	m := typeIn(t, "notes.txt", "the counterValue went up\n", "cou")

	m.Update(testkit.Key(tea.KeyTab))

	if got := m.Docs.Current().Buf.String(); got != "the counterValue went up\ncounterValue" {
		t.Fatalf("Tab should complete a word from the file, got %q", got)
	}
}

func TestLeavingTheWordClosesTheListAndItsPreview(t *testing.T) {
	m := typeIn(t, "loop.ts", "\n", "for (")

	if m.Docs.Assist.Suggesting() || strings.Contains(ansi.Strip(m.View()), "let index") {
		t.Fatalf("no list or preview past the word:\n%s", ansi.Strip(m.View()))
	}

	e := m.Docs.Current()
	m.Update(assist.CompletionMsg{Path: e.Path, Items: []lsp.CompletionItem{{Label: "for", Kind: "keyword"}}})

	if m.Docs.Assist.Suggesting() {
		t.Fatal("a late list for a word already left is ignored")
	}
}

func TestEnterOnAWordAlreadyCompleteStartsANewLine(t *testing.T) {
	m := typeIn(t, "notes.txt", "the counter\n", "counter")
	m.Update(testkit.Key(tea.KeyEnter))

	if got := m.Docs.Current().Buf.String(); got != "the counter\ncounter\n" || m.Docs.Assist.Suggesting() {
		t.Fatalf("got %q", got)
	}
}

func withSettings(t *testing.T, change func(*config.Settings)) func(*routing.Model) {
	t.Helper()

	return func(m *routing.Model) {
		s := m.Cfg.Settings
		change(&s)
		m.ApplySettings(s)
	}
}

func typeWith(t *testing.T, change func(*config.Settings), name, content, typed string) *routing.Model {
	t.Helper()
	m, dir, _ := testkit.Setup(t)
	withSettings(t, change)(m)
	path := filepath.Join(dir, name)
	os.WriteFile(path, []byte(content), 0o644)
	m.Session.Open(path)
	m.Docs.Current().GoTo(buffer.Pos{Row: strings.Count(content, "\n")})

	for _, r := range typed {
		m.Update(testkit.Key(tea.KeyRunes, r))
	}

	return m
}

func TestTheSuggestionsSettingDecidesWhenTheListOpens(t *testing.T) {
	off := typeWith(t, func(s *config.Settings) { s.Suggestions = "off" }, "loop.ts", "\n", "for")

	if off.Docs.Assist.Suggesting() {
		t.Fatal("off: typing opens nothing")
	}

	off.Update(testkit.Key(tea.KeyCtrlAt))

	if !off.Docs.Assist.Suggesting() {
		t.Fatal("off: ctrl+space still opens the list")
	}

	if dot := typeWith(t, func(s *config.Settings) { s.Suggestions = "dot" }, "loop.ts", "\n", "for"); dot.Docs.Assist.Suggesting() {
		t.Fatal("after a dot: a plain word opens nothing")
	}
}

func TestEachPartOfSuggestionsCanBeTurnedOff(t *testing.T) {
	noWords := typeWith(t, func(s *config.Settings) { s.SuggestFileWords = "off" }, "notes.txt", "the counterValue went up\n", "cou")

	if noWords.Docs.Assist.Suggesting() {
		t.Fatal("no file words: nothing to suggest in a plain text file")
	}

	noPreview := typeWith(t, func(s *config.Settings) { s.SuggestionPreview = false }, "loop.ts", "\n", "for")

	if !noPreview.Docs.Assist.Suggesting() || noPreview.Docs.Assist.GhostText(noPreview.Docs.Current()) != "" {
		t.Fatal("no preview: nothing dimmed after the cursor")
	}

	m := testkit.OpenA(t)
	withSettings(t, func(s *config.Settings) { s.SuggestionDocs = false })(m)
	e := m.Docs.Current()
	e.GoTo(buffer.Pos{Col: len("hello foo")})
	m.Update(assist.CompletionMsg{Path: e.Path, Items: []lsp.CompletionItem{{Label: "foobar", Insert: "foobar", Documentation: "Makes a foobar."}}})

	if strings.Contains(ansi.Strip(m.View()), "Makes a foobar.") {
		t.Fatal("no docs: no panel beside the list")
	}

	withSettings(t, func(s *config.Settings) { s.ArgumentHints = false })(m)
	m.Update(assist.SignatureMsg{Path: e.Path, Help: &lsp.Signature{Label: "greet(name string)"}})

	if strings.Contains(ansi.Strip(m.View()), "greet(name string)") {
		t.Fatal("no argument hints")
	}
}
