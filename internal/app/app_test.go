package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type fakeClip struct{ s string }

func (f *fakeClip) ReadAll() (string, error) { return f.s, nil }
func (f *fakeClip) WriteAll(s string) error  { f.s = s; return nil }

func key(t tea.KeyType, r ...rune) tea.KeyMsg { return tea.KeyMsg{Type: t, Runes: r} }

func click(x, y int) tea.MouseMsg {
	return tea.MouseMsg{X: x, Y: y, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft}
}

// fixture: a.txt, b.txt in a temp dir; app sized 80x20.
func setup(t *testing.T) (*Model, string, *fakeClip) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("hello foo\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "b.txt"), []byte("bbb\n"), 0o644)
	clip := &fakeClip{}
	m := New(dir, clip)
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 20})
	return m, dir, clip
}

func TestOpenEditSaveQuitGuard(t *testing.T) {
	m, dir, _ := setup(t)
	m.Update(key(tea.KeyEnter)) // open a.txt (first node)
	m.Update(key(tea.KeyRunes, '!'))
	if _, cmd := m.Update(key(tea.KeyCtrlQ)); cmd != nil {
		t.Fatal("quit with unsaved changes must ask first")
	}
	m.Update(key(tea.KeyCtrlS))
	if b, _ := os.ReadFile(filepath.Join(dir, "a.txt")); string(b) != "!hello foo\n" {
		t.Fatalf("saved %q", b)
	}
	if _, cmd := m.Update(key(tea.KeyCtrlQ)); cmd == nil {
		t.Fatal("quit after save should exit")
	}
}

func TestMouseTreeAndTabs(t *testing.T) {
	m, _, _ := setup(t)
	m.Update(click(3, 1)) // a.txt
	m.Update(click(3, 2)) // b.txt
	if len(m.tabs) != 2 || m.active != 1 {
		t.Fatalf("tabs %d active %d", len(m.tabs), m.active)
	}
	m.View()
	first := m.tabHits[0]
	m.Update(click(editorX+first.x0+1, 0))
	if m.active != 0 {
		t.Fatal("clicking a tab should activate it")
	}
	m.Update(key(tea.KeyRunes, 'x')) // dirty a.txt
	m.View()
	closeX := editorX + m.tabHits[0].x1 - 2
	m.Update(click(closeX, 0))
	if len(m.tabs) != 2 {
		t.Fatal("closing a dirty tab must ask first")
	}
	m.Update(click(closeX, 0))
	if len(m.tabs) != 1 {
		t.Fatal("second click should close")
	}
}

func TestFindPrompt(t *testing.T) {
	m, _, _ := setup(t)
	m.Update(key(tea.KeyEnter))
	m.Update(key(tea.KeyCtrlF))
	m.Update(key(tea.KeyRunes, 'f', 'o', 'o'))
	m.Update(key(tea.KeyEnter))
	if got := m.ed().Buf.SelectedText(); got != "foo" {
		t.Fatalf("find selected %q", got)
	}
	if !strings.Contains(m.View(), "1 match") {
		t.Fatal("prompt should show match count")
	}
	m.Update(key(tea.KeyEsc))
	if m.focus != focusEditor || m.ed().Query != "" {
		t.Fatal("esc should close find")
	}
}

func TestClipboard(t *testing.T) {
	m, _, clip := setup(t)
	m.Update(key(tea.KeyEnter))
	m.Update(key(tea.KeyCtrlA))
	m.Update(key(tea.KeyCtrlX))
	if clip.s != "hello foo\n" || m.ed().Buf.String() != "" {
		t.Fatalf("cut: clip %q buf %q", clip.s, m.ed().Buf.String())
	}
	m.Update(key(tea.KeyCtrlV))
	m.Update(key(tea.KeyCtrlV))
	if got := m.ed().Buf.String(); got != "hello foo\nhello foo\n" {
		t.Fatalf("paste: %q", got)
	}
}

func TestViewFitsScreen(t *testing.T) {
	m, _, _ := setup(t)
	m.Update(key(tea.KeyEnter))
	lines := strings.Split(m.View(), "\n")
	if len(lines) != 20 {
		t.Fatalf("height %d", len(lines))
	}
	for i, l := range lines {
		if w := lipgloss.Width(l); w != 80 {
			t.Fatalf("line %d width %d", i, w)
		}
	}
}

func TestManyTabsStayOnOneRow(t *testing.T) {
	m, dir, _ := setup(t)
	for i := 0; i < 15; i++ {
		p := filepath.Join(dir, strings.Repeat("x", 8)+string(rune('a'+i))+".txt")
		os.WriteFile(p, []byte("x"), 0o644)
		m.Open(p)
	}
	m.active = 7
	lines := strings.Split(m.View(), "\n")
	if len(lines) != 20 {
		t.Fatalf("height %d, tab bar must not wrap", len(lines))
	}
	if !strings.Contains(lines[0], "xxxxxxxxh.txt") {
		t.Fatalf("active tab not visible in bar: %q", lines[0])
	}
	if !strings.Contains(lines[1], "1 x") {
		t.Fatalf("editor should start on row 1: %q", lines[1])
	}
}
