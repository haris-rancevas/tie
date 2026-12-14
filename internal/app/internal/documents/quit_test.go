package documents_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"tie/internal/app/internal/routing"
	"tie/internal/app/internal/testkit"
	"tie/internal/ui"
)

func dirtyQuitDialog(t *testing.T) (*routing.Model, string) {
	t.Helper()
	m, dir, _ := testkit.Setup(t)
	m.Update(testkit.Key(tea.KeyEnter))
	m.Update(testkit.Key(tea.KeyRunes, '!'))
	m.Update(testkit.Key(tea.KeyCtrlQ))

	if m.Confirm == nil {
		t.Fatal("quitting with unsaved changes should open a dialog")
	}

	return m, filepath.Join(dir, "a.txt")
}

func quits(cmd tea.Cmd) bool {
	if cmd == nil {
		return false
	}

	_, ok := cmd().(tea.QuitMsg)

	return ok
}

func TestQuitWithUnsavedChangesAsksAndNamesTheFiles(t *testing.T) {
	m, _ := dirtyQuitDialog(t)
	view := ansi.Strip(m.View())

	for _, label := range []string{"Save", "Discard", "Cancel"} {
		if !strings.Contains(view, " "+label+" ") {
			t.Errorf("missing short button %q", label)
		}
	}

	if !strings.Contains(view, "Quit without saving?") || !strings.Contains(view, "a.txt") {
		t.Fatalf("dialog should ask and name the file:\n%s", view)
	}

	if _, cmd := m.Update(testkit.Key(tea.KeyCtrlQ)); quits(cmd) {
		t.Fatal("a second ctrl+q must not slip past the dialog")
	}

	m.Update(testkit.Key(tea.KeyEsc))

	if m.Confirm != nil || !m.Docs.Current().Buf.Dirty {
		t.Fatal("esc cancels and keeps the edit")
	}
}

func TestEnterSavesEverythingThenQuits(t *testing.T) {
	m, path := dirtyQuitDialog(t)
	_, cmd := m.Update(testkit.Key(tea.KeyEnter))

	if b, _ := os.ReadFile(path); string(b) != "!hello foo\n" || !quits(cmd) {
		t.Fatalf("saved %q, quit %v", b, quits(cmd))
	}
}

func TestQuitWithoutSavingLeavesTheFileAsItWas(t *testing.T) {
	m, path := dirtyQuitDialog(t)

	for y, line := range testkit.ScreenLines(m) {
		if x := strings.Index(line, "Discard"); x >= 0 {
			m.Update(testkit.MouseAt(ansi.StringWidth(line[:x])+1, y, tea.MouseActionMotion, tea.MouseButtonNone))

			if m.Pointer != ui.PointerHand {
				t.Fatal("a dialog button should show the hand pointer")
			}

			_, cmd := m.Update(testkit.MouseAt(ansi.StringWidth(line[:x])+1, y, tea.MouseActionPress, tea.MouseButtonLeft))

			if b, _ := os.ReadFile(path); string(b) != "hello foo\n" || !quits(cmd) {
				t.Fatalf("file %q, quit %v", b, quits(cmd))
			}

			return
		}
	}

	t.Fatal("no Discard button")
}

func TestFailedSaveOnQuitKeepsEditsForRetry(t *testing.T) {
	m, path := dirtyQuitDialog(t)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(path, 0o700); err != nil {
		t.Fatal(err)
	}

	_, cmd := m.Update(testkit.Key(tea.KeyEnter))
	e := m.Docs.Current()
	if quits(cmd) || e == nil || !e.Buf.Dirty || e.Buf.String() != "!hello foo\n" {
		t.Fatal("failed save should leave the edited document open and dirty")
	}

	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	m.Update(testkit.Key(tea.KeyCtrlQ))
	_, cmd = m.Update(testkit.Key(tea.KeyEnter))
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "!hello foo\n" || !quits(cmd) {
		t.Fatalf("save retry got %q, %v", data, err)
	}
}
