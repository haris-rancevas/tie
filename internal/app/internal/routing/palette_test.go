package routing_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"tie/internal/app/internal/routing"
	"tie/internal/app/internal/testkit"
	"tie/internal/app/internal/window"
	"tie/internal/core/buffer"
	"tie/internal/core/lsp"
	"tie/internal/feature/assist"
	"tie/internal/feature/explorer"
	"tie/internal/ui/icons"
)

func TestPaletteOpensFiles(t *testing.T) {
	m, dir, _ := testkit.Setup(t)
	m.Update(testkit.Key(tea.KeyCtrlP))
	testkit.TypeInto(m, "b.txt")
	m.Update(testkit.Key(tea.KeyEnter))

	if m.Palette != nil || m.Docs.Current() == nil || m.Docs.Current().Path != filepath.Join(dir, "b.txt") {
		t.Fatal("palette should open the chosen file and close")
	}
}

func TestPaletteRunsCommands(t *testing.T) {
	m := testkit.OpenA(t)
	m.Update(testkit.Key(tea.KeyCtrlP))
	testkit.TypeInto(m, ">select all")
	m.Update(testkit.Key(tea.KeyEnter))

	if m.Docs.Current().Buf.SelectedText() != "hello foo\n" {
		t.Fatal("command should run")
	}
}

func TestGoToLine(t *testing.T) {
	m, dir, _ := testkit.Setup(t)
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("1\n2\n3\n"), 0o644)
	m.Update(testkit.Key(tea.KeyEnter))
	m.Update(tea.WindowSizeMsg{Width: 140, Height: 20})
	m.RunAction("goToLine")
	testkit.TypeInto(m, "3")
	m.Update(testkit.Key(tea.KeyEnter))

	if m.Docs.Current().Buf.Cursor.Row != 2 {
		t.Fatalf("cursor %v", m.Docs.Current().Buf.Cursor)
	}
}

func TestPaletteChangesSettings(t *testing.T) {
	m := testkit.OpenA(t)
	m.Update(testkit.Key(tea.KeyCtrlP))
	testkit.TypeInto(m, ">tab width: 8")
	m.Update(testkit.Key(tea.KeyEnter))

	if m.Cfg.Settings.TabWidth != 8 {
		t.Fatalf("tab width %d", m.Cfg.Settings.TabWidth)
	}
}

func TestPaletteListsCommandsBeyondTheMenus(t *testing.T) {
	m := testkit.OpenTwoTabs(t)
	active := m.Docs.Tabs.Index()
	m.Update(testkit.Key(tea.KeyCtrlP))
	testkit.TypeInto(m, ">next tab")
	m.Update(testkit.Key(tea.KeyEnter))

	if m.Docs.Tabs.Index() == active {
		t.Fatal("Next tab is not in any menu but should run from the palette")
	}
}

func TestRecentlyOpenedFileComesFirst(t *testing.T) {
	m, dir, _ := testkit.Setup(t)
	m.Session.Open(filepath.Join(dir, "a.txt"))
	m.Session.Open(filepath.Join(dir, "b.txt"))
	m.Update(testkit.Key(tea.KeyCtrlP))
	m.View()
	view := ansi.Strip(m.Palette.View())

	if !strings.Contains(view, "recent") || strings.Index(view, "b.txt") > strings.Index(view, "a.txt") {
		t.Fatalf("the latest file should lead the list:\n%s", view)
	}
}

func TestPaletteHasNoMetaEntriesAndShowsToggleState(t *testing.T) {
	m := testkit.OpenA(t)
	m.Cfg.Settings.ShowHiddenFiles = true
	m.Update(testkit.Key(tea.KeyCtrlP))
	testkit.TypeInto(m, ">")
	m.View()

	for _, entry := range m.PaletteCommands() {
		if entry.Action == "palette" || entry.Action == "goToLine" {
			t.Errorf("%q opens the palette from the palette", entry.Label)
		}
	}

	testkit.TypeInto(m, "show hidden")
	m.View()

	if view := ansi.Strip(m.Palette.View()); !strings.Contains(view, icons.UI().CheckboxOn+"  Show hidden files") {
		t.Fatalf("toggle should show its state:\n%s", view)
	}
}

func TestSymbolsFromTheLanguageServerFillThePalette(t *testing.T) {
	m := testkit.OpenA(t)
	m.Update(testkit.Key(tea.KeyCtrlP))
	testkit.TypeInto(m, "@")
	m.ApplyLSPEffect(assist.Effect{Symbols: &assist.Symbols{Path: m.Docs.Current().Path, Items: []lsp.Symbol{
		{Name: "greet", Kind: "function", Position: lsp.Position{Line: 0, Character: 6}},
	}}})
	m.View()

	if view := ansi.Strip(m.Palette.View()); !strings.Contains(view, "greet") || !strings.Contains(view, "function") {
		t.Fatalf("symbols should appear:\n%s", view)
	}

	m.Update(testkit.Key(tea.KeyEnter))

	if c := m.Docs.Current().Buf.Cursor; c.Row != 0 || c.Col != 6 {
		t.Fatalf("choosing a symbol should jump to it, cursor %v", c)
	}

	m.Update(testkit.Key(tea.KeyCtrlP))
	m.ApplyLSPEffect(assist.Effect{Symbols: &assist.Symbols{Path: "/elsewhere.go"}})

	if m.Palette == nil {
		t.Fatal("symbols for another file are ignored")
	}
}

func typeAndFinishSearch(m *routing.Model, text string) {
	var cmd tea.Cmd

	for _, r := range text {
		_, cmd = m.Update(testkit.Key(tea.KeyRunes, r))
	}

	testkit.Deliver(m, cmd)
}

func TestFindInFolderSearchesThatFolderAndOpensTheMatch(t *testing.T) {
	m, dir, _ := testkit.Setup(t)
	lib := filepath.Join(dir, "lib", "x.go")
	os.MkdirAll(filepath.Dir(lib), 0o755)
	os.WriteFile(lib, []byte("package lib\n\nfunc Hello() {}\n"), 0o644)
	m.Tree.Update(explorer.Refresh{})

	testkit.RightClick(m, 3, testkit.TreeY(0))
	testkit.ChooseMenuItem(t, m, m.Cfg.Menus.ExplorerItem, "Find in Folder")

	if screen := testkit.ScreenText(m); !strings.Contains(screen, "Search text in lib/") {
		t.Fatalf("the search names its folder:\n%s", screen)
	}

	typeAndFinishSearch(m, "hello")
	screen := testkit.ScreenText(m)

	if !strings.Contains(screen, "lib/x.go:3  func Hello() {}") || strings.Contains(screen, "a.txt:1") {
		t.Fatalf("only the folder's matches show:\n%s", screen)
	}

	m.Update(testkit.Key(tea.KeyEnter))

	if e := m.Docs.Current(); e == nil || e.Path != lib || e.Buf.Cursor != (buffer.Pos{Row: 2, Col: 5}) {
		t.Fatalf("the match opens at its line and column, palette %v", m.Palette != nil)
	}
}

func TestFindInFilesFromThePaletteSearchesTheProject(t *testing.T) {
	m, dir, _ := testkit.Setup(t)
	m.Update(testkit.Key(tea.KeyCtrlP))
	testkit.TypeInto(m, ">find in files")
	m.Update(testkit.Key(tea.KeyEnter))

	if screen := testkit.ScreenText(m); !strings.Contains(screen, "Search text in "+filepath.Base(dir)+"/") {
		t.Fatalf("the search names the project:\n%s", screen)
	}

	typeAndFinishSearch(m, "hello")

	if screen := testkit.ScreenText(m); !strings.Contains(screen, "a.txt:1  hello foo") {
		t.Fatalf("project matches show:\n%s", screen)
	}
}

func TestRightClickingTheProjectNameSearchesTheWholeProject(t *testing.T) {
	m, _, _ := testkit.Setup(t)
	testkit.RightClick(m, 3, window.BodyTop)
	testkit.ChooseMenuItem(t, m, m.Cfg.Menus.ExplorerEmpty, "Find in Folder")
	typeAndFinishSearch(m, "hello")

	if !strings.Contains(testkit.ScreenText(m), "a.txt:1  hello foo") {
		t.Fatalf("project matches show:\n%s", testkit.ScreenText(m))
	}
}

func TestTypingAFileNameInThePaletteSearchesNoFiles(t *testing.T) {
	m, _, _ := testkit.Setup(t)
	m.Update(testkit.Key(tea.KeyCtrlP))

	for _, r := range "a.txt" {
		if _, cmd := m.Update(testkit.Key(tea.KeyRunes, r)); cmd != nil {
			t.Fatalf("typing %q in file mode started background work", r)
		}
	}
}

func TestClosedPaletteCannotReplaceAnotherFoldersResults(t *testing.T) {
	m, dir, _ := testkit.Setup(t)
	folder := filepath.Join(dir, "lib")

	if err := os.Mkdir(folder, 0o755); err != nil {
		t.Fatal(err)
	}

	m.OpenPaletteIn("%", dir)
	_, cmd := m.Update(testkit.Key(tea.KeyRunes, []rune("hello")...))
	late := cmd()
	m.Update(testkit.Key(tea.KeyEsc))
	m.OpenPaletteIn("%", folder)
	typeAndFinishSearch(m, "hello")
	m.Update(late)

	if view := testkit.ScreenText(m); strings.Contains(view, "a.txt:1") || !strings.Contains(view, "No matches") {
		t.Fatalf("results from the closed palette reached the next folder:\n%s", view)
	}
}
