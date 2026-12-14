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
	"tie/internal/app/internal/window"
	"tie/internal/feature/assist"
)

const (
	hoveredSource = "package main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(1)\n}\n"
	printlnHover  = "a ...any"
)

func goFileWithServer(t *testing.T) *routing.Model {
	if _, err := exec.LookPath("gopls"); err != nil || testing.Short() {
		t.Skip("gopls not installed")
	}

	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module x\n\ngo 1.21\n"), 0o644)
	path := filepath.Join(dir, "main.go")
	os.WriteFile(path, []byte(hoveredSource), 0o644)
	m := routing.New(dir, &testkit.FakeClip{}, config.Default())
	t.Cleanup(m.Close)
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	testkit.Drive(t, m, m.Session.Open(path), func(msg tea.Msg) bool { _, ok := msg.(assist.DiagnosticsMsg); return ok })

	return m
}

func TestMovingIntoTheTreeHidesTheHoverPopup(t *testing.T) {
	m := goFileWithServer(t)
	_, cmd := m.Update(testkit.MouseAt(m.EditorX()+m.Docs.Current().GutterWidth()+4+5, testkit.EditorY(5), tea.MouseActionMotion, tea.MouseButtonNone))
	testkit.Drive(t, m, cmd, func(msg tea.Msg) bool { _, ok := msg.(assist.HoverMsg); return ok })

	if !strings.Contains(ansi.Strip(m.View()), printlnHover) {
		t.Fatalf("no hover popup:\n%s", ansi.Strip(m.View()))
	}

	m.Update(testkit.MouseAt(window.SidebarPadding+1, testkit.TreeY(0), tea.MouseActionMotion, tea.MouseButtonNone))

	if strings.Contains(ansi.Strip(m.View()), printlnHover) {
		t.Fatalf("hover popup still shown after the pointer left the editor:\n%s", ansi.Strip(m.View()))
	}
}

func goFileOpen(t *testing.T) *routing.Model {
	m, dir, _ := testkit.Setup(t)
	path := filepath.Join(dir, "x.go")
	os.WriteFile(path, []byte("package x\n\nfunc Hello() {}\n"), 0o644)
	m.Session.Open(path)
	m.View()

	return m
}

func moveWith(m *routing.Model, x, y int, modifier string) {
	msg := testkit.MouseAt(x, y, tea.MouseActionMotion, tea.MouseButtonNone)
	msg.Ctrl, msg.Alt = modifier == "ctrl", modifier == "alt"
	m.Update(msg)
}

func TestHoldingCtrlOverAnIdentifierUnderlinesIt(t *testing.T) {
	m := goFileOpen(t)
	x, y := testkit.TextCell(m, 7, 2)
	moveWith(m, x, y, "ctrl")

	if start, end, ok := m.Docs.Current().Link(); !ok || start.Col != 5 || end.Col != 10 {
		t.Fatalf("link %v-%v %v, want Hello", start, end, ok)
	}

	moveWith(m, x, y, "")

	if _, _, ok := m.Docs.Current().Link(); ok {
		t.Fatal("releasing ctrl should drop the underline")
	}
}

func TestDefinitionModifierIsAKeybinding(t *testing.T) {
	m := goFileOpen(t)
	delete(m.Cfg.Keymap.Editor, "ctrl+click")
	m.Cfg.Keymap.Editor["alt+click"] = "goToDefinition"
	x, y := testkit.TextCell(m, 7, 2)
	moveWith(m, x, y, "ctrl")

	if _, _, ok := m.Docs.Current().Link(); ok {
		t.Fatal("ctrl is no longer the modifier")
	}

	moveWith(m, x, y, "alt")

	if _, _, ok := m.Docs.Current().Link(); !ok {
		t.Fatal("alt should now underline")
	}
}

func TestCtrlHoverOnAGoImportUnderlinesTheWholePath(t *testing.T) {
	m, dir, _ := testkit.Setup(t)
	path := filepath.Join(dir, "x.go")
	os.WriteFile(path, []byte("package x\n\nimport (\n\t\"fmt\"\n\tstr \"github.com/a/b-c\"\n)\n"), 0o644)
	m.Session.Open(path)
	m.View()
	x, y := testkit.TextCell(m, 18, 4)
	moveWith(m, x, y, "ctrl")
	start, end, ok := m.Docs.Current().Link()

	if !ok || start.Col != 6 || end.Col != 22 {
		t.Fatalf("link %v-%v %v, want the whole import path", start, end, ok)
	}
}
