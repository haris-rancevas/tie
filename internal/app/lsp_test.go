package app

import (
	"ide/config"

	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func drive(t *testing.T, m *Model, cmd tea.Cmd, done func(tea.Msg) bool) {
	t.Helper()
	msgs := make(chan tea.Msg, 64)
	var run func(tea.Cmd)
	run = func(c tea.Cmd) {
		if c != nil {
			go func() { msgs <- c() }()
		}
	}
	run(cmd)
	deadline := time.After(20 * time.Second)
	for {
		select {
		case msg := <-msgs:
			if batch, ok := msg.(tea.BatchMsg); ok {
				for _, c := range batch {
					run(c)
				}
				continue
			}
			if msg == nil {
				continue
			}
			_, next := m.Update(msg)
			run(next)
			if done(msg) {
				return
			}
		case <-deadline:
			t.Fatal("timed out waiting for message")
		}
	}
}

func TestLSPWithGopls(t *testing.T) {
	if _, err := exec.LookPath("gopls"); err != nil || testing.Short() {
		t.Skip("gopls not installed")
	}
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module x\n\ngo 1.21\n"), 0o644)
	path := filepath.Join(dir, "main.go")
	src := "package main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(undefinedVar)\n}\n"
	os.WriteFile(path, []byte(src), 0o644)

	m := New(dir, &fakeClip{}, config.Default())
	defer m.Close()
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})

	drive(t, m, m.Open(path), func(msg tea.Msg) bool {
		_, ok := msg.(diagMsg)
		return ok && len(m.activeEditor().Diags) > 0
	})
	if !strings.Contains(ansi.Strip(m.View()), "●") {
		t.Fatal("no diagnostic marker in view")
	}

	_, cmd := m.Update(tea.MouseMsg{X: m.editorX() + m.activeEditor().GutterWidth() + 4 + 5, Y: editorY(5), Action: tea.MouseActionMotion, Button: tea.MouseButtonNone})
	drive(t, m, cmd, func(msg tea.Msg) bool { _, ok := msg.(hoverMsg); return ok })
	if !strings.Contains(ansi.Strip(m.View()), "a ...any") {
		t.Fatalf("no hover popup:\n%s", ansi.Strip(m.View()))
	}

	m.activeEditor().GoTo(m.hover.pos)
	_, cmd = m.Update(key(tea.KeyCtrlD))
	drive(t, m, cmd, func(msg tea.Msg) bool { _, ok := msg.(defMsg); return ok })
	if !strings.HasSuffix(m.activeEditor().Path, filepath.Join("fmt", "print.go")) {
		t.Fatalf("definition opened %s", m.activeEditor().Path)
	}
	if line := string(m.activeEditor().Buf.Lines[m.activeEditor().Buf.Cursor.Row]); !strings.Contains(line, "func Println") {
		t.Fatalf("cursor not on definition: %q", line)
	}
}

func TestOverlay(t *testing.T) {
	base := "aaaaaaaaaa\nbbbbbbbbbb\ncccccccccc"
	got := overlay(base, "XY\nZW", 3, 1)
	if want := "aaaaaaaaaa\nbbbXYbbbbb\ncccZWccccc"; got != want {
		t.Fatalf("got\n%s", got)
	}
	if got := overlay(base, "XY", 9, 2); got != "aaaaaaaaaa\nbbbbbbbbbb\nccccccccc"+"XY" {
		t.Fatalf("right edge: %q", got)
	}
}
