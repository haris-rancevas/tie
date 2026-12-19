package explorer

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"

	"tie/config"
	"tie/internal/ui"
	"tie/internal/ui/theme"
)

const (
	sidebarInset    = 3
	sidebarTop      = 2
	firstTreeRow    = sidebarTop + HeaderHeight
	narrowSidebar   = 16
	longFolderName  = "a-folder-name-far-too-long-for-the-sidebar"
	toggleHiddenKey = "H"
)

var sidebarArea = ui.Area{Y: sidebarTop, W: 30, H: 20}

func unfocused() bool { return false }

func sidebarOn(t *testing.T, dir string, focused func() bool) *Model {
	t.Helper()
	s := New(dir, config.Default(), sidebarInset, focused)
	s.SetArea(sidebarArea)

	return s
}

func dirWithFiles(t *testing.T, names ...string) string {
	t.Helper()
	dir := t.TempDir()

	for _, name := range names {
		os.WriteFile(filepath.Join(dir, name), []byte(name), 0o644)
	}

	return dir
}

func sidebarRows(s *Model) []string { return strings.Split(s.View(), "\n") }

func backgroundOf(color lipgloss.Color) string {
	return termenv.TrueColor.Color(string(color)).Sequence(true)
}

func motionAt(x, y int) tea.MouseMsg {
	return tea.MouseMsg{X: x, Y: y, Action: tea.MouseActionMotion, Button: tea.MouseButtonNone}
}

func TestSidebarClickTakesFocusAndReleaseOpensTheRowsFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.txt")
	os.WriteFile(path, []byte("a"), 0o644)
	s := New(dir, config.Default(), sidebarInset, unfocused)
	s.SetArea(sidebarArea)
	firstRow := sidebarTop + HeaderHeight
	press := tea.MouseMsg{X: sidebarInset + 1, Y: firstRow, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft}
	pressed := s.Update(press)

	if len(pressed.Msgs) == 0 || pressed.Msgs[0] != (ui.TakeFocus{}) {
		t.Fatalf("press replied %+v, want focus first", pressed.Msgs)
	}

	release := press
	release.Action = tea.MouseActionRelease
	released := s.Update(release)

	if len(released.Msgs) != 1 {
		t.Fatalf("release replied %+v, want one message", released.Msgs)
	}

	if opened, ok := released.Msgs[0].(OpenFile); !ok || opened.Path != path {
		t.Fatalf("release replied %+v, want %s opened", released.Msgs, path)
	}
}

func TestSidebarEscAsksToFocusTheEditor(t *testing.T) {
	s := sidebarOn(t, dirWithFiles(t, "a.txt"), unfocused)
	reply := s.Update(tea.KeyMsg{Type: tea.KeyEsc})

	if len(reply.Msgs) != 1 || reply.Msgs[0] != (FocusEditor{}) {
		t.Fatalf("esc replied %+v, want the editor focused", reply.Msgs)
	}
}

func TestSidebarToggleHiddenBindingAsksToToggleHiddenFiles(t *testing.T) {
	cfg := config.Default()
	cfg.Keymap.Tree[toggleHiddenKey] = toggleHiddenAction
	s := New(dirWithFiles(t, "a.txt"), cfg, sidebarInset, unfocused)
	s.SetArea(sidebarArea)
	reply := s.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(toggleHiddenKey)})

	if len(reply.Msgs) != 1 || reply.Msgs[0] != (ToggleHidden{}) {
		t.Fatalf("%s replied %+v, want hidden files toggled", toggleHiddenKey, reply.Msgs)
	}
}

func TestSidebarDrawsTheCursorRowSelectedOnlyWhileFocused(t *testing.T) {
	focused := false
	s := sidebarOn(t, dirWithFiles(t, "a.txt"), func() bool { return focused })
	cursorRow := HeaderHeight
	selected := backgroundOf(theme.TreeSelected)

	if strings.Contains(sidebarRows(s)[cursorRow], selected) {
		t.Fatal("an unfocused sidebar should not draw its cursor row selected")
	}

	focused = true

	if !strings.Contains(sidebarRows(s)[cursorRow], selected) {
		t.Fatal("a focused sidebar should draw its cursor row selected")
	}
}

func TestPointerLeavingTheSidebarClearsItsHoveredRow(t *testing.T) {
	s := sidebarOn(t, dirWithFiles(t, "a.txt", "b.txt"), unfocused)
	secondRow := firstTreeRow + 1
	hovered := backgroundOf(theme.TreeHoverFill)
	s.Update(motionAt(sidebarInset+1, secondRow))

	if !strings.Contains(sidebarRows(s)[secondRow-sidebarTop], hovered) {
		t.Fatal("the row under the pointer should be drawn hovered")
	}

	s.Update(ui.Away(motionAt(sidebarArea.W+5, secondRow)))

	if strings.Contains(sidebarRows(s)[secondRow-sidebarTop], hovered) {
		t.Fatal("the hovered row should clear once the pointer leaves the sidebar")
	}
}

func TestALongRootNameIsCutToOneHeaderLine(t *testing.T) {
	root := filepath.Join(t.TempDir(), longFolderName)
	os.Mkdir(root, 0o755)
	s := New(root, config.Default(), sidebarInset, unfocused)
	s.SetArea(ui.Area{W: narrowSidebar, H: sidebarArea.H})
	rows := sidebarRows(s)
	header := strings.TrimRight(ansi.Strip(rows[0]), " ")

	if !strings.HasSuffix(header, folderNameOverrun) || strings.TrimSpace(ansi.Strip(rows[1])) != "" {
		t.Fatalf("header rows %q, %q: want the name cut with %s on one line", header, ansi.Strip(rows[1]), folderNameOverrun)
	}
}

func TestTheTreeScrollsBeforeTheCursorPassesTheSidebarsBottom(t *testing.T) {
	treeRows := sidebarArea.H - HeaderHeight
	names := make([]string, treeRows+HeaderHeight)

	for i := range names {
		names[i] = fmt.Sprintf("f%02d.txt", i)
	}

	s := sidebarOn(t, dirWithFiles(t, names...), unfocused)

	for range treeRows {
		s.Update(tea.KeyMsg{Type: tea.KeyDown})
	}

	if below := names[treeRows]; !strings.Contains(ansi.Strip(s.View()), below) {
		t.Fatalf("cursor moved to %s but the sidebar does not show it", below)
	}
}

// italic marks hidden and ignored rows, which a new item is not.
const italic = "\x1b[3;"

func TestNewItemsAreNamedInTheirOwnRow(t *testing.T) {
	defer lipgloss.SetColorProfile(lipgloss.ColorProfile())
	lipgloss.SetColorProfile(termenv.TrueColor)
	s := sidebarOn(t, t.TempDir(), unfocused)

	for _, action := range []string{"newFile", "newFolder"} {
		s.Update(Run{Action: action, Target: Selected})

		for _, r := range "fresh" {
			s.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		}

		if !s.Editing() || !strings.Contains(ansi.Strip(s.View()), "fresh") || strings.Contains(s.View(), italic) {
			t.Fatalf("%s: the name is typed in the tree:\n%s", action, ansi.Strip(s.View()))
		}

		s.Update(tea.KeyMsg{Type: tea.KeyEsc})

		if s.Editing() || strings.Contains(ansi.Strip(s.View()), "fresh") {
			t.Fatalf("%s: Esc drops the new row", action)
		}
	}
}
