package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"ide/config"
	"ide/internal/buffer"
	"ide/internal/langserver"
	"ide/internal/lsp"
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
