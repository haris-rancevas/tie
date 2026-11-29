package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

// drive runs cmd (and every command it leads to) through m.Update until
// done(msg) is true or the timeout passes, like the Bubble Tea runtime would.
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

	m := New(dir, &fakeClip{})
	defer m.Close()
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})

	// diagnostics arrive and show in the gutter
	drive(t, m, m.Open(path), func(msg tea.Msg) bool {
		_, ok := msg.(diagMsg)
		return ok && len(m.ed().Diags) > 0
	})
	if !strings.Contains(ansi.Strip(m.View()), "●") {
		t.Fatal("no diagnostic marker in view")
	}

	// hovering over Println shows a popup with its docs
	// row 5 is on screen line 6 (tab bar is line 0); x = editorX + gutter(3) + tab(4) + "fmt."(4)
	_, cmd := m.Update(tea.MouseMsg{X: editorX + 3 + 4 + 5, Y: 6, Action: tea.MouseActionMotion, Button: tea.MouseButtonNone})
	drive(t, m, cmd, func(msg tea.Msg) bool { _, ok := msg.(hoverMsg); return ok })
	if !strings.Contains(ansi.Strip(m.View()), "a ...any") {
		t.Fatalf("no hover popup:\n%s", ansi.Strip(m.View()))
	}

	// F12 on Println jumps into fmt
	m.ed().GoTo(m.hover.pos)
	_, cmd = m.Update(key(tea.KeyF12))
	drive(t, m, cmd, func(msg tea.Msg) bool { _, ok := msg.(defMsg); return ok })
	if !strings.HasSuffix(m.ed().Path, filepath.Join("fmt", "print.go")) {
		t.Fatalf("definition opened %s", m.ed().Path)
	}
	if line := string(m.ed().Buf.Lines[m.ed().Buf.Cursor.Row]); !strings.Contains(line, "func Println") {
		t.Fatalf("cursor not on definition: %q", line)
	}
}

func TestOverlay(t *testing.T) {
	base := "aaaaaaaaaa\nbbbbbbbbbb\ncccccccccc"
	got := overlay(base, "XY\nZW", 3, 1)
	if want := "aaaaaaaaaa\nbbbXYbbbbb\ncccZWccccc"; got != want {
		t.Fatalf("got\n%s", got)
	}
	if got := overlay(base, "XY", 9, 2); got != "aaaaaaaaaa\nbbbbbbbbbb\nccccccccc" + "XY" {
		t.Fatalf("right edge: %q", got)
	}
}
