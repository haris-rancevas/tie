package routing_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"tie/config"
	"tie/internal/app/internal/routing"
	"tie/internal/app/internal/testkit"
	"tie/internal/core/watch"
)

func answerInTree(t *testing.T, m *routing.Model, text string) {
	t.Helper()

	if !m.Tree.Editing() {
		t.Fatal("no name being edited in the tree")
	}

	m.Update(testkit.Key(tea.KeyCtrlU))

	for _, r := range text {
		m.Update(testkit.Key(tea.KeyRunes, r))
	}

	m.Update(testkit.Key(tea.KeyEnter))
}

func TestRightClickRenameFile(t *testing.T) {
	m, dir, _ := testkit.Setup(t)
	testkit.ClickTree(m, 0)
	testkit.RightClick(m, 3, testkit.TreeY(0))
	testkit.ChooseMenuItem(t, m, m.Cfg.Menus.ExplorerItem, "Rename")
	answerInTree(t, m, "c.txt")

	if testkit.Exists(filepath.Join(dir, "a.txt")) || !testkit.Exists(filepath.Join(dir, "c.txt")) {
		t.Fatal("file not renamed on disk")
	}

	if m.Docs.Current().Path != filepath.Join(dir, "c.txt") {
		t.Fatalf("open tab not retargeted: %s", m.Docs.Current().Path)
	}
}

func TestRightClickEmptySpaceCreatesFolderAndFile(t *testing.T) {
	m, dir, _ := testkit.Setup(t)
	testkit.RightClick(m, 3, testkit.TreeY(12))
	testkit.ChooseMenuItem(t, m, m.Cfg.Menus.ExplorerEmpty, "New Folder")
	answerInTree(t, m, "lib")

	if !testkit.Exists(filepath.Join(dir, "lib")) {
		t.Fatal("folder not created")
	}

	testkit.RightClick(m, 3, testkit.TreeY(12))
	testkit.ChooseMenuItem(t, m, m.Cfg.Menus.ExplorerEmpty, "New File")
	answerInTree(t, m, "lib/x.go")
	created := filepath.Join(dir, "lib", "x.go")

	if !testkit.Exists(created) || m.Docs.Current().Path != created {
		t.Fatal("new file should be created and opened")
	}
}

func TestCopyPathFromContextMenu(t *testing.T) {
	m, dir, clip := testkit.Setup(t)
	testkit.RightClick(m, 3, testkit.TreeY(1))
	testkit.ChooseMenuItem(t, m, m.Cfg.Menus.ExplorerItem, "Copy Relative Path")

	if clip.Text != "b.txt" {
		t.Fatalf("clipboard %q", clip.Text)
	}

	if row, _ := testkit.ToastAt(m, "Copied relative path"); row != testkit.TreeY(1)-2 {
		t.Fatalf("toast should sit right above b.txt's row, found at row %d", row)
	}

	testkit.RightClick(m, 3, testkit.TreeY(1))
	testkit.ChooseMenuItem(t, m, m.Cfg.Menus.ExplorerItem, "Copy Full Path")

	if clip.Text != filepath.Join(dir, "b.txt") {
		t.Fatalf("clipboard %q", clip.Text)
	}

	if row, _ := testkit.ToastAt(m, "Copied full path"); row != testkit.TreeY(1)-2 {
		t.Fatalf("full path toast at row %d", row)
	}
}

func TestSuccessfulActionsStayQuiet(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	m, dir, _ := testkit.Setup(t)
	m.Update(testkit.Key(tea.KeyEnter))
	m.Update(testkit.Key(tea.KeyRunes, '!'))
	m.Status = "save failed: disk full"
	m.Update(testkit.Key(tea.KeyCtrlS))

	if m.Status != "" {
		t.Fatalf("a successful save should clear the old message, got %q", m.Status)
	}

	m.Status = "earlier error"
	testkit.RightClick(m, 3, testkit.TreeY(1))
	testkit.ChooseMenuItem(t, m, m.Cfg.Menus.ExplorerItem, "Delete")
	testkit.ChooseMenuItem(t, m, m.Cfg.Menus.ConfirmDelete, "Move to Trash")

	if testkit.Exists(filepath.Join(dir, "b.txt")) {
		t.Fatal("b.txt should be in the trash")
	}

	if m.Status != "" {
		t.Fatalf("trashing should not leave a message, got %q", m.Status)
	}
}

func TestEscClosesContextMenu(t *testing.T) {
	m, _, _ := testkit.Setup(t)
	testkit.RightClick(m, 3, testkit.TreeY(0))
	m.Update(testkit.Key(tea.KeyEsc))

	if m.Menu != nil {
		t.Fatal("esc should close the menu")
	}
}

func TestExplorerShowsFoldersCreatedOutsideTheIDE(t *testing.T) {
	dir := t.TempDir()
	m := routing.New(dir, &testkit.FakeClip{}, config.Default())
	defer m.Close()
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 20})
	cmd := m.Session.Watcher.Wait()
	os.Mkdir(filepath.Join(dir, "made-elsewhere"), 0o755)
	testkit.Drive(t, m, cmd, func(tea.Msg) bool { return strings.Contains(ansi.Strip(m.View()), "made-elsewhere") })
}

const (
	hiddenFileName  = ".hidden"
	toggleHiddenKey = "H"
	globalToggleKey = "ctrl+h"
	toggleHidden    = "toggleHidden"
	selectedRow     = 1
)

func TestDeleteConfirmOpensAtTheSidebarMiddleOnTheSelectedRow(t *testing.T) {
	m, _, _ := testkit.Setup(t)
	m.Update(testkit.Key(tea.KeyDown))
	m.Update(testkit.Key(tea.KeyBackspace))

	if m.Menu == nil {
		t.Fatal("delete should open its confirm menu")
	}

	wantX := max(0, min(m.SidebarWidth()/2, m.W-m.Menu.Width()))
	wantY := max(0, min(testkit.TreeY(selectedRow), m.H-1-m.Menu.Height()))

	if m.Menu.X != wantX || m.Menu.Y != wantY {
		t.Fatalf("confirm menu at %d,%d, want %d,%d", m.Menu.X, m.Menu.Y, wantX, wantY)
	}
}

func hiddenShown(t *testing.T, m *routing.Model, dir string) bool {
	t.Helper()
	os.WriteFile(filepath.Join(dir, hiddenFileName), nil, 0o644)
	m.Update(watch.ChangedMsg{})

	return treeRowOf(m, hiddenFileName) != missingTreeRow
}

func TestGlobalToggleHiddenBindingDoesNothing(t *testing.T) {
	m, dir, _ := testkit.Setup(t)
	m.Cfg.Keymap.Global[globalToggleKey] = toggleHidden
	m.Update(testkit.Key(tea.KeyCtrlH))

	if m.Cfg.Settings.ShowHiddenFiles || hiddenShown(t, m, dir) {
		t.Fatal("toggleHidden was never a global action; a global binding must not toggle hidden files")
	}
}

func TestTreeToggleHiddenBindingShowsHiddenFiles(t *testing.T) {
	m, dir, _ := testkit.Setup(t)
	m.Cfg.Keymap.Tree[toggleHiddenKey] = toggleHidden
	m.Update(testkit.Key(tea.KeyRunes, []rune(toggleHiddenKey)...))

	if !m.Cfg.Settings.ShowHiddenFiles || !hiddenShown(t, m, dir) {
		t.Fatal("a tree binding to toggleHidden should show hidden files")
	}
}

const (
	confirmShortcutKey = "y"
	confirmDeleteLabel = "Move to Trash"
	menuBorder         = "▕"
)

func TestDeleteConfirmShowsNoShortcuts(t *testing.T) {
	m, _, _ := testkit.Setup(t)
	m.Cfg.Keymap.Tree[confirmShortcutKey] = "confirmDelete"
	m.Update(testkit.Key(tea.KeyDown))
	m.Update(testkit.Key(tea.KeyBackspace))

	for _, line := range testkit.ScreenLines(m) {
		_, afterLabel, found := strings.Cut(line, confirmDeleteLabel)

		if !found {
			continue
		}

		if shortcut, _, _ := strings.Cut(afterLabel, menuBorder); strings.TrimSpace(shortcut) != "" {
			t.Fatalf("the delete confirm should show no shortcuts, found %q in %q", shortcut, line)
		}

		return
	}

	t.Fatalf("no %q item on screen", confirmDeleteLabel)
}

func TestExplorerMenuShowsNoTreeShortcuts(t *testing.T) {
	m, _, _ := testkit.Setup(t)
	testkit.RightClick(m, 3, testkit.TreeY(0))

	if menu := m.Menu.View(); strings.Contains(menu, "backspace") {
		t.Fatalf("tree keys only work with the tree focused, so the menu should not list them:\n%s", menu)
	}
}

func TestDeletingAnOpenFileLeavesItUnsavedUntilSaveRecreatesIt(t *testing.T) {
	m, dir, _ := testkit.Setup(t)
	testkit.ClickTree(m, 0)
	testkit.RightClick(m, 3, testkit.TreeY(0))
	testkit.ChooseMenuItem(t, m, m.Cfg.Menus.ExplorerItem, "Delete")
	testkit.ChooseMenuItem(t, m, m.Cfg.Menus.ConfirmDelete, "Move to Trash")
	path := filepath.Join(dir, "a.txt")

	if testkit.Exists(path) || !m.Docs.Current().Buf.Dirty {
		t.Fatal("the deleted file's tab should be unsaved")
	}

	m.Update(testkit.Key(tea.KeyCtrlS))

	if text, _ := os.ReadFile(path); string(text) != "hello foo\n" || m.Docs.Current().Buf.Dirty {
		t.Fatalf("save should recreate the file, got %q", text)
	}
}
