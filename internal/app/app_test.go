package app_test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"tie/config"
	"tie/internal/app/internal/routing"
	"tie/internal/app/internal/testkit"
	"tie/internal/app/internal/window"
	"tie/internal/core/update"
	"tie/internal/feature/explorer"
	"tie/internal/ui/icons"
)

func TestOpenEditSaveQuitGuard(t *testing.T) {
	m, dir, _ := testkit.Setup(t)
	m.Update(testkit.Key(tea.KeyEnter))
	m.Update(testkit.Key(tea.KeyRunes, '!'))

	if _, cmd := m.Update(testkit.Key(tea.KeyCtrlQ)); cmd != nil {
		t.Fatal("quit with unsaved changes must ask first")
	}

	m.Update(testkit.Key(tea.KeyEsc))
	m.Update(testkit.Key(tea.KeyCtrlS))

	if b, _ := os.ReadFile(filepath.Join(dir, "a.txt")); string(b) != "!hello foo\n" {
		t.Fatalf("saved %q", b)
	}

	if _, cmd := m.Update(testkit.Key(tea.KeyCtrlQ)); cmd == nil {
		t.Fatal("quit after save should exit")
	}
}

func TestMouseTreeAndTabs(t *testing.T) {
	m, _, _ := testkit.Setup(t)
	testkit.KeepFromTree(m, 0)
	testkit.KeepFromTree(m, 1)

	if len(m.Docs.Tabs.Documents()) != 2 || m.Docs.Tabs.Index() != 1 {
		t.Fatalf("tabs %d active %d", len(m.Docs.Tabs.Documents()), m.Docs.Tabs.Index())
	}

	m.View()
	m.Update(testkit.Click(testkit.TabCenter(t, m, 0), testkit.TabBarY))

	if m.Docs.Tabs.Index() != 0 {
		t.Fatal("clicking a tab should activate it")
	}

	m.Update(testkit.Key(tea.KeyRunes, 'x'))
	m.View()
	closeX := testkit.FirstCloseX(t, m)
	m.Update(testkit.Click(closeX, testkit.TabBarY))

	if len(m.Docs.Tabs.Documents()) != 2 {
		t.Fatal("closing a dirty tab must ask first")
	}

	m.Update(testkit.Click(closeX, testkit.TabBarY))

	if len(m.Docs.Tabs.Documents()) != 1 {
		t.Fatal("second click should close")
	}
}

func TestFindPrompt(t *testing.T) {
	m, _, _ := testkit.Setup(t)
	m.Update(testkit.Key(tea.KeyEnter))
	m.Update(testkit.Key(tea.KeyCtrlF))
	m.Update(testkit.Key(tea.KeyRunes, 'f', 'o', 'o'))
	m.Update(testkit.Key(tea.KeyEnter))

	if got := m.Docs.Current().Buf.SelectedText(); got != "foo" {
		t.Fatalf("find selected %q", got)
	}

	if !strings.Contains(m.View(), "1 of 1") {
		t.Fatal("prompt should show which match is selected")
	}

	m.Update(testkit.Key(tea.KeyEsc))

	if strings.Contains(testkit.ScreenText(m), "Find:") || strings.Contains(testkit.ScreenText(m), "1 of 1") {
		t.Fatal("esc should close find")
	}
}

func TestClipboard(t *testing.T) {
	m, _, clip := testkit.Setup(t)
	m.Update(testkit.Key(tea.KeyEnter))
	m.Update(testkit.Key(tea.KeyCtrlA))
	m.Update(testkit.Key(tea.KeyCtrlX))

	if clip.Text != "hello foo\n" || m.Docs.Current().Buf.String() != "" {
		t.Fatalf("cut: clip %q buf %q", clip.Text, m.Docs.Current().Buf.String())
	}

	m.Update(testkit.Key(tea.KeyCtrlV))
	m.Update(testkit.Key(tea.KeyCtrlV))

	if got := m.Docs.Current().Buf.String(); got != "hello foo\nhello foo\n" {
		t.Fatalf("paste: %q", got)
	}
}

func TestViewFitsScreen(t *testing.T) {
	m, _, _ := testkit.Setup(t)
	m.Update(testkit.Key(tea.KeyEnter))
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
	m, dir, _ := testkit.Setup(t)

	for i := 0; i < 15; i++ {
		p := filepath.Join(dir, strings.Repeat("x", 8)+string(rune('a'+i))+".txt")
		os.WriteFile(p, []byte("x"), 0o644)
		m.Session.Open(p)
	}

	m.Session.Open(filepath.Join(dir, "xxxxxxxxh.txt"))
	lines := strings.Split(m.View(), "\n")

	if len(lines) != 20 {
		t.Fatalf("height %d, tab bar must not wrap", len(lines))
	}

	if !strings.Contains(lines[testkit.TabBarY], "xxxxxxxxh.txt") {
		t.Fatalf("active tab not visible in bar: %q", lines[testkit.TabBarY])
	}

	if !strings.Contains(lines[testkit.EditorY(0)], "1 "+icons.UI().GutterRule+" x") {
		t.Fatalf("editor should start right below the tab bar: %q", lines[testkit.EditorY(0)])
	}
}

func TestCtrlClickWithoutLanguageServerExplains(t *testing.T) {
	m := testkit.OpenA(t)
	x, y := testkit.TextCell(m, 6, 0)
	press := testkit.MouseAt(x, y, tea.MouseActionPress, tea.MouseButtonLeft)
	press.Ctrl = true
	m.Update(press)

	if m.Status != "no language server for this file" {
		t.Fatalf("status %q", m.Status)
	}

	if m.Docs.Current().Buf.Cursor.Col != 6 {
		t.Fatal("ctrl+click should still move the cursor")
	}
}

func TestPointerRestingOnTextSchedulesHover(t *testing.T) {
	m := testkit.OpenA(t)
	x, y := testkit.TextCell(m, 1, 0)
	_, cmd := m.Update(testkit.MouseAt(x, y, tea.MouseActionMotion, tea.MouseButtonNone))

	if cmd == nil || m.Docs.Assist.HoverTarget().Col != 1 {
		t.Fatal("motion over text should schedule a hover")
	}

	_, cmd = m.Update(testkit.MouseAt(m.EditorX(), y, tea.MouseActionMotion, tea.MouseButtonNone))

	if cmd != nil {
		t.Fatal("motion over the gutter should not hover")
	}
}

func TestDragInEditorSelectsThroughApp(t *testing.T) {
	m := testkit.OpenA(t)
	x0, y := testkit.TextCell(m, 0, 0)
	x1, _ := testkit.TextCell(m, 5, 0)
	m.Update(testkit.MouseAt(x0, y, tea.MouseActionPress, tea.MouseButtonLeft))
	m.Update(testkit.MouseAt(x1, y, tea.MouseActionMotion, tea.MouseButtonLeft))
	m.Update(testkit.MouseAt(x1, 30, tea.MouseActionRelease, tea.MouseButtonNone))

	if got := m.Docs.Current().Buf.SelectedText(); got != "hello" {
		t.Fatalf("selected %q", got)
	}
}

func TestWheelOverTreeScrollsTree(t *testing.T) {
	m, dir, _ := testkit.Setup(t)

	for i := 0; i < 30; i++ {
		os.WriteFile(filepath.Join(dir, fmt.Sprintf("f%02d.txt", i)), nil, 0o644)
	}

	m.Tree.Update(explorer.Refresh{})
	m.Update(testkit.MouseAt(3, 5, tea.MouseActionPress, tea.MouseButtonWheelDown))

	if first := testkit.ScreenLines(m)[testkit.TreeY(0)]; !strings.Contains(first, "f01.txt") {
		t.Fatalf("tree should scroll three rows down to f01.txt, first row %q", first)
	}
}

func TestClickOnStatusBarDoesNothing(t *testing.T) {
	m := testkit.OpenA(t)
	before := m.Docs.Current().Buf.Cursor
	m.Update(testkit.MouseAt(40, 19, tea.MouseActionPress, tea.MouseButtonLeft))

	if m.Docs.Current().Buf.Cursor != before || m.Focus != window.FocusEditor {
		t.Fatal("status bar click changed state")
	}
}

func TestGlobalShortcutsComeFromKeymap(t *testing.T) {
	m := testkit.OpenA(t)
	m.Cfg.Keymap.Global = map[string]string{"ctrl+t": "save"}
	m.Update(testkit.Key(tea.KeyRunes, 'Z'))
	m.Update(testkit.Key(tea.KeyCtrlT))

	if m.Docs.Current().Buf.Dirty {
		t.Fatal("ctrl+t mapped to save should have saved")
	}
}

func TestEmptyProjectJustSaysNothingHere(t *testing.T) {
	m, dir, _ := testkit.Setup(t)
	view := ansi.Strip(m.View())

	if !strings.Contains(view, "Nothing here") || strings.Contains(view, "~~~~") {
		t.Fatalf("empty state:\n%s", view)
	}

	for _, line := range strings.Split(view, "\n") {
		if _, editorSide, split := strings.Cut(line, "│"); split && strings.Contains(strings.ToUpper(editorSide), strings.ToUpper(filepath.Base(dir))) {
			t.Fatalf("the empty editor area should not repeat the folder name: %q", editorSide)
		}
	}
}

func TestSidebarShrinksOnNarrowWindowsButNotPastItsMinimum(t *testing.T) {
	m := testkit.OpenA(t)
	m.Update(tea.WindowSizeMsg{Width: 50, Height: 20})

	if m.SidebarWidth() != max(m.MinSidebarWidth(), 50-window.PaneGap-window.MinEditorWidth) {
		t.Fatalf("sidebar %d at 50 columns", m.SidebarWidth())
	}

	for i, line := range strings.Split(m.View(), "\n") {
		if w := lipgloss.Width(line); w != 50 {
			t.Fatalf("line %d is %d wide", i, w)
		}
	}

	m.Cfg.Settings.SidebarWidth = m.MinSidebarWidth() + 10
	m.Update(tea.WindowSizeMsg{Width: 200, Height: 20})

	if m.SidebarWidth() != m.Cfg.Settings.SidebarWidth {
		t.Fatal("wide windows use the configured width")
	}
}

func TestUpdateDialogShowsInstallingUntilTheInstallFinishes(t *testing.T) {
	for _, finished := range []tea.Msg{update.InstalledMsg{Version: "v9.0.0"}, update.FailedMsg{Err: errors.New("offline")}} {
		m, _, _ := testkit.Setup(t)
		m.Update(update.AvailableMsg{Release: update.Release{Version: "v9.0.0"}})

		if m.Confirm == nil {
			t.Fatal("an available update should be offered")
		}

		m.Update(testkit.Key(tea.KeyEnter))

		if m.Confirm == nil || !strings.Contains(ansi.Strip(m.View()), "Installing tie v9.0.0") {
			t.Fatalf("the dialog should stay open while installing:\n%s", ansi.Strip(m.View()))
		}

		for _, k := range []tea.KeyType{tea.KeyEnter, tea.KeyEsc} {
			m.Update(testkit.Key(k))
		}

		if m.Confirm == nil {
			t.Fatal("keys must not close the dialog mid-install")
		}

		m.Update(finished)

		if m.Confirm != nil {
			t.Fatalf("the dialog should close once %T arrives", finished)
		}
	}
}

func TestCtrlSlashTogglesALineCommentForTheFileType(t *testing.T) {
	m, dir, _ := testkit.Setup(t)
	path := filepath.Join(dir, "run.sh")
	os.WriteFile(path, []byte("echo hi\n"), 0o644)
	m.Session.Open(path)
	m.Update(testkit.Key(tea.KeyCtrlUnderscore))

	if got := m.Docs.Current().Buf.String(); got != "# echo hi\n" {
		t.Fatalf("got %q", got)
	}
}

func TestWithoutNerdFontsTheScreenHasNoGlyphTheTerminalCannotDraw(t *testing.T) {
	m, _, _ := testkit.Setup(t)
	m.UsePlainGlyphs()
	m.Update(testkit.Key(tea.KeyEnter))

	if i := strings.IndexFunc(m.View(), func(r rune) bool { return r >= 0xe000 && r <= 0xf8ff || r >= 0xf0000 && r <= 0xfffff }); i >= 0 {
		t.Fatalf("nerd glyph left in the screen at byte %d", i)
	}
}

func TestUserIconsApply(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "icons.json"), []byte(`{"byExtension": {".txt": {"glyph": "T", "color": "#fff"}}}`), 0o644)
	cfg, err := config.Load(dir)

	if err != nil {
		t.Fatal(err)
	}

	defer icons.Configure(config.Default().Icons)
	t.Cleanup(routing.New(t.TempDir(), &testkit.FakeClip{}, cfg).Close)

	if got := icons.For("a.txt", false, false).Glyph; got != "T" {
		t.Fatalf("glyph %q", got)
	}
}

type nothingHappened struct{}

func TestLargeFilesGetTheirColoursFromTheBackground(t *testing.T) {
	m, dir, _ := testkit.Setup(t)
	path := filepath.Join(dir, "big.go")
	os.WriteFile(path, []byte("package main\n"+strings.Repeat("var x = 1 // filler\n", 5000)), 0o644)
	m.Session.Open(path)
	uncoloured := m.View()

	_, work := m.Update(nothingHappened{})
	testkit.Deliver(m, work)

	if m.View() == uncoloured {
		t.Fatal("the large file should be coloured once the background work is in")
	}
}

func TestATinyWindowDoesNotCrash(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.txt")
	os.WriteFile(path, []byte("hello\n"), 0o644)
	m := routing.New(dir, &testkit.FakeClip{}, config.Default())
	defer m.Close()
	testkit.Deliver(m, m.Session.Open(path))

	for height := range 6 {
		m.Update(tea.WindowSizeMsg{Width: 140, Height: height})
		m.View()
	}
}
