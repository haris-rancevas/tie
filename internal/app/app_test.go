package app

import (
	"ide/config"
	"ide/internal/icons"

	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

type fakeClip struct{ s string }

func (f *fakeClip) ReadAll() (string, error) { return f.s, nil }
func (f *fakeClip) WriteAll(s string) error  { f.s = s; return nil }

const tabBarY = 0

func treeY(row int) int { return treeTop + row }

func editorY(row int) int { return editorTop + row }

func key(t tea.KeyType, r ...rune) tea.KeyMsg { return tea.KeyMsg{Type: t, Runes: r} }

func click(x, y int) tea.MouseMsg {
	return tea.MouseMsg{X: x, Y: y, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft}
}

func setup(t *testing.T) (*Model, string, *fakeClip) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("hello foo\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "b.txt"), []byte("bbb\n"), 0o644)
	clip := &fakeClip{}
	m := New(dir, clip, config.Default())
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 20})
	return m, dir, clip
}

func TestOpenEditSaveQuitGuard(t *testing.T) {
	m, dir, _ := setup(t)
	m.Update(key(tea.KeyEnter))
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
	m.Update(click(3, treeY(0)))
	m.Update(click(3, treeY(1)))
	if len(m.tabs.Editors) != 2 || m.tabs.Active != 1 {
		t.Fatalf("tabs %d active %d", len(m.tabs.Editors), m.tabs.Active)
	}
	m.View()
	first := m.tabs.Span(0)
	m.Update(click(m.editorX()+first.Start+1, tabBarY))
	if m.tabs.Active != 0 {
		t.Fatal("clicking a tab should activate it")
	}
	m.Update(key(tea.KeyRunes, 'x'))
	m.View()
	closeX := m.editorX() + m.tabs.Span(0).End - 2
	m.Update(click(closeX, tabBarY))
	if len(m.tabs.Editors) != 2 {
		t.Fatal("closing a dirty tab must ask first")
	}
	m.Update(click(closeX, tabBarY))
	if len(m.tabs.Editors) != 1 {
		t.Fatal("second click should close")
	}
}

func TestFindPrompt(t *testing.T) {
	m, _, _ := setup(t)
	m.Update(key(tea.KeyEnter))
	m.Update(key(tea.KeyCtrlF))
	m.Update(key(tea.KeyRunes, 'f', 'o', 'o'))
	m.Update(key(tea.KeyEnter))
	if got := m.activeEditor().Buf.SelectedText(); got != "foo" {
		t.Fatalf("find selected %q", got)
	}
	if !strings.Contains(m.View(), "1 match") {
		t.Fatal("prompt should show match count")
	}
	m.Update(key(tea.KeyEsc))
	if m.focus != focusEditor || m.activeEditor().Query != "" {
		t.Fatal("esc should close find")
	}
}

func TestClipboard(t *testing.T) {
	m, _, clip := setup(t)
	m.Update(key(tea.KeyEnter))
	m.Update(key(tea.KeyCtrlA))
	m.Update(key(tea.KeyCtrlX))
	if clip.s != "hello foo\n" || m.activeEditor().Buf.String() != "" {
		t.Fatalf("cut: clip %q buf %q", clip.s, m.activeEditor().Buf.String())
	}
	m.Update(key(tea.KeyCtrlV))
	m.Update(key(tea.KeyCtrlV))
	if got := m.activeEditor().Buf.String(); got != "hello foo\nhello foo\n" {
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
	m.tabs.Active = 7
	lines := strings.Split(m.View(), "\n")
	if len(lines) != 20 {
		t.Fatalf("height %d, tab bar must not wrap", len(lines))
	}
	if !strings.Contains(lines[tabBarY], "xxxxxxxxh.txt") {
		t.Fatalf("active tab not visible in bar: %q", lines[tabBarY])
	}
	if !strings.Contains(lines[editorY(0)], "1 x") {
		t.Fatalf("editor should start right below the tab bar: %q", lines[editorY(0)])
	}
}

func mouseAt(x, y int, action tea.MouseAction, button tea.MouseButton) tea.MouseMsg {
	return tea.MouseMsg{X: x, Y: y, Action: action, Button: button}
}

func textCell(m *Model, col, row int) (x, y int) {
	return m.editorX() + m.activeEditor().GutterWidth() + col, editorY(row)
}

func openA(t *testing.T) *Model {
	m, _, _ := setup(t)
	m.Update(key(tea.KeyEnter))
	return m
}

func TestCtrlClickWithoutLanguageServerExplains(t *testing.T) {
	m := openA(t)
	x, y := textCell(m, 6, 0)
	press := mouseAt(x, y, tea.MouseActionPress, tea.MouseButtonLeft)
	press.Ctrl = true
	m.Update(press)
	if m.status != "no language server for this file" {
		t.Fatalf("status %q", m.status)
	}
	if m.activeEditor().Buf.Cursor.Col != 6 {
		t.Fatal("ctrl+click should still move the cursor")
	}
}

func TestPointerRestingOnTextSchedulesHover(t *testing.T) {
	m := openA(t)
	x, y := textCell(m, 1, 0)
	_, cmd := m.Update(mouseAt(x, y, tea.MouseActionMotion, tea.MouseButtonNone))
	if cmd == nil || m.hover.pos.Col != 1 {
		t.Fatal("motion over text should schedule a hover")
	}
	_, cmd = m.Update(mouseAt(m.editorX(), y, tea.MouseActionMotion, tea.MouseButtonNone))
	if cmd != nil {
		t.Fatal("motion over the gutter should not hover")
	}
}

func TestDragInEditorSelectsThroughApp(t *testing.T) {
	m := openA(t)
	x0, y := textCell(m, 0, 0)
	x1, _ := textCell(m, 5, 0)
	m.Update(mouseAt(x0, y, tea.MouseActionPress, tea.MouseButtonLeft))
	m.Update(mouseAt(x1, y, tea.MouseActionMotion, tea.MouseButtonLeft))
	m.Update(mouseAt(x1, 30, tea.MouseActionRelease, tea.MouseButtonNone))
	if got := m.activeEditor().Buf.SelectedText(); got != "hello" {
		t.Fatalf("selected %q", got)
	}
}

func TestWheelOverTreeScrollsTree(t *testing.T) {
	m, dir, _ := setup(t)
	for i := 0; i < 30; i++ {
		os.WriteFile(filepath.Join(dir, fmt.Sprintf("f%02d.txt", i)), nil, 0o644)
	}
	m.tree.Refresh()
	m.Update(mouseAt(3, 5, tea.MouseActionPress, tea.MouseButtonWheelDown))
	if m.tree.FirstVisible != 3 {
		t.Fatalf("tree scrolled to %d", m.tree.FirstVisible)
	}
}

func TestClickOnStatusBarDoesNothing(t *testing.T) {
	m := openA(t)
	before := m.activeEditor().Buf.Cursor
	m.Update(mouseAt(40, 19, tea.MouseActionPress, tea.MouseButtonLeft))
	if m.activeEditor().Buf.Cursor != before || m.focus != focusEditor {
		t.Fatal("status bar click changed state")
	}
}

func TestStatusBarShowsLanguageServerState(t *testing.T) {
	m, dir, _ := setup(t)
	path := filepath.Join(dir, "x.go")
	os.WriteFile(path, []byte("package x\n"), 0o644)
	m.Open(path)
	cases := map[serverStatus]string{
		serverRunning:     "gopls ●",
		serverUnavailable: "gopls unavailable",
	}
	for status, want := range cases {
		m.lsp.servers["go"] = languageServer{status: status}
		if !strings.Contains(m.View(), want) {
			t.Errorf("status %d: missing %q", status, want)
		}
	}
}

func TestCtrlOOpensSettingsAsAPageAndEscClosesIt(t *testing.T) {
	m := openA(t)
	m.Update(key(tea.KeyCtrlO))
	screen := ansi.Strip(m.View())
	if !strings.Contains(screen, "Settings") || !strings.Contains(screen, "Keybindings") || !strings.Contains(screen, "Theme") || strings.Contains(screen, "hello foo") {
		t.Fatalf("settings should replace the editor, with sections in the sidebar:\n%s", screen)
	}
	m.Update(key(tea.KeyEsc))
	if m.settings != nil || !strings.Contains(ansi.Strip(m.View()), "hello foo") {
		t.Fatal("esc should bring the editor back")
	}
}

func TestClickingASectionShowsIt(t *testing.T) {
	m := openA(t)
	m.Update(key(tea.KeyCtrlO))
	m.View()
	m.Update(click(sidebarPadding, treeY(1)))
	if !strings.Contains(ansi.Strip(m.View()), "Tab width") {
		t.Fatal("clicking Editor should show its settings")
	}
}

func TestApplyingSettingsUpdatesUIAndSavesFile(t *testing.T) {
	m := openA(t)
	m.cfg.Dir = t.TempDir()
	changed := m.cfg.Settings
	changed.SidebarWidth = 20
	changed.ShowHiddenFiles = true
	m.applySettings(changed)
	if m.editorX() != 20+paneGap || !m.tree.ShowHidden {
		t.Fatal("settings not applied to the UI")
	}
	saved, err := config.Load(m.cfg.Dir)
	if err != nil || saved.Settings.SidebarWidth != 20 {
		t.Fatalf("settings not saved: %v", err)
	}
}

func TestGlobalShortcutsComeFromKeymap(t *testing.T) {
	m := openA(t)
	m.cfg.Keymap.Global = map[string]string{"ctrl+t": "save"}
	m.Update(key(tea.KeyRunes, 'Z'))
	m.Update(key(tea.KeyCtrlT))
	if m.activeEditor().Buf.Dirty {
		t.Fatal("ctrl+t mapped to save should have saved")
	}
}

func openTwoTabs(t *testing.T) *Model {
	m, _, _ := setup(t)
	m.Update(click(3, treeY(0)))
	m.Update(click(3, treeY(1)))
	m.View()
	return m
}

func tabNames(m *Model) string {
	var names []string
	for _, e := range m.tabs.Editors {
		names = append(names, filepath.Base(e.Path))
	}
	return strings.Join(names, ",")
}

func tabCenter(m *Model, i int) int {
	return m.editorX() + (m.tabs.Span(i).Start+m.tabs.Span(i).End)/2 - 2
}

func TestDraggingATabReordersTabs(t *testing.T) {
	m := openTwoTabs(t)
	m.Update(mouseAt(tabCenter(m, 0), tabBarY, tea.MouseActionPress, tea.MouseButtonLeft))
	m.Update(mouseAt(tabCenter(m, 1), tabBarY, tea.MouseActionMotion, tea.MouseButtonLeft))
	m.Update(mouseAt(tabCenter(m, 1), tabBarY, tea.MouseActionRelease, tea.MouseButtonNone))
	if got := tabNames(m); got != "b.txt,a.txt" {
		t.Fatalf("order %s", got)
	}
	if filepath.Base(m.activeEditor().Path) != "a.txt" {
		t.Fatal("the dragged tab should stay active")
	}
}

func TestHoveringATabHighlightsItsCloseMark(t *testing.T) {
	m := openTwoTabs(t)
	before := m.tabs.Label(0)
	m.Update(mouseAt(tabCenter(m, 0), tabBarY, tea.MouseActionMotion, tea.MouseButtonNone))
	if m.tabs.Hovered() != 0 || m.tabs.Label(0) == before {
		t.Fatal("hovered tab should render differently")
	}
	m.Update(mouseAt(tabCenter(m, 0), 5, tea.MouseActionMotion, tea.MouseButtonNone))
	if m.tabs.Hovered() != -1 {
		t.Fatal("leaving the tab bar clears hover")
	}
}

func TestMiddleClickClosesTab(t *testing.T) {
	m := openTwoTabs(t)
	m.Update(mouseAt(tabCenter(m, 0), tabBarY, tea.MouseActionPress, tea.MouseButtonMiddle))
	if tabNames(m) != "b.txt" {
		t.Fatalf("tabs %s", tabNames(m))
	}
}

func TestUnsavedTabShowsStarAndKeepsCloseButton(t *testing.T) {
	m := openA(t)
	m.Update(key(tea.KeyRunes, 'x'))
	label := ansi.Strip(m.tabs.Label(0))
	if !strings.Contains(label, "a.txt*") || !strings.Contains(label, "×") {
		t.Fatalf("label %q", label)
	}
	if !strings.Contains(ansi.Strip(m.View()), "a.txt*") {
		t.Fatal("status bar should mark the unsaved file too")
	}
}

func TestEmptyProjectJustSaysNothingHere(t *testing.T) {
	m, dir, _ := setup(t)
	view := ansi.Strip(m.View())
	if !strings.Contains(view, "Nothing here") || strings.Contains(view, "~~~~") {
		t.Fatalf("empty state:\n%s", view)
	}
	if strings.Contains(strings.ToUpper(view), strings.ToUpper(filepath.Base(dir))) {
		t.Fatal("the project name must not be shown")
	}
}

func TestSidebarShrinksOnNarrowWindows(t *testing.T) {
	m := openA(t)
	m.Update(tea.WindowSizeMsg{Width: 50, Height: 20})
	if m.sidebarWidth() != 50-paneGap-minEditorWidth {
		t.Fatalf("sidebar %d at 50 columns", m.sidebarWidth())
	}
	for i, line := range strings.Split(m.View(), "\n") {
		if w := lipgloss.Width(line); w != 50 {
			t.Fatalf("line %d is %d wide", i, w)
		}
	}
	m.Update(tea.WindowSizeMsg{Width: 200, Height: 20})
	if m.sidebarWidth() != m.cfg.Settings.SidebarWidth {
		t.Fatal("wide windows use the configured width")
	}
}

func TestTabsShowTheFileIcon(t *testing.T) {
	m := openTwoTabs(t)
	label := ansi.Strip(m.tabs.Label(0))
	if strings.TrimSpace(label) != icons.For("a.txt", false, false).Glyph+" a.txt ×" {
		t.Fatalf("label %q", label)
	}
	if m.tabs.Label(1) == m.tabs.Label(0) {
		t.Fatal("active tab must look different")
	}
}

func TestHoverPopupIsCompact(t *testing.T) {
	m := openA(t)
	box := ansi.Strip(m.renderPopup("```go\nfunc Println(a ...any)\n```\n\n---\n\n### Details\n\nPrints things."))
	lines := strings.Split(box, "\n")
	if strings.TrimSpace(strings.Trim(lines[1], "│")) == "" {
		t.Fatalf("first content row should not be blank:\n%s", box)
	}
	if strings.Contains(box, "---") || strings.Contains(box, "###") {
		t.Fatalf("markdown syntax leaked into the popup:\n%s", box)
	}
	if !strings.Contains(box, "func Println(a ...any)") || !strings.Contains(box, "Prints things.") {
		t.Fatalf("content missing:\n%s", box)
	}
}

func TestHoverPopupNeverCoversTheHoveredLineOrBars(t *testing.T) {
	m := openA(t)
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 24})
	bare := strings.Split(ansi.Strip(m.View()), "\n")
	m.hover.popup = m.renderPopup(strings.Repeat("line of docs\n\n", 12))
	for _, anchor := range []int{2, 10, 21} {
		m.hover.x, m.hover.y = 40, anchor
		lines := strings.Split(ansi.Strip(m.View()), "\n")
		fromPopupColumn := func(row int) string { return string([]rune(lines[row])[40:]) }
		if strings.ContainsAny(fromPopupColumn(anchor), "│╭╰─") {
			t.Errorf("anchor %d covered: %q", anchor, lines[anchor])
		}
		if lines[0] != bare[0] || lines[len(lines)-1] != bare[len(bare)-1] {
			t.Errorf("anchor %d: menu or status bar covered", anchor)
		}
		if strings.Count(strings.Join(lines, "\n"), "╭") != 1 || strings.Count(strings.Join(lines, "\n"), "╰") != 1 {
			t.Errorf("anchor %d: popup frame incomplete", anchor)
		}
	}
}

func TestHoverLinksShowOnlyTheirText(t *testing.T) {
	m := openA(t)
	box := ansi.Strip(m.renderPopup("See [https://example.com/x](https://example.com/x) and [Open](file:///a/b.go#1,2)."))
	if strings.Count(box, "https://example.com/x") != 1 || strings.Contains(box, "file://") {
		t.Fatalf("links:\n%s", box)
	}
}

func TestSavedKeybindingsApplyToEditorTreeAndFile(t *testing.T) {
	m := openA(t)
	m.cfg.Dir = t.TempDir()
	k := m.cfg.Keymap
	k.Editor = map[string]string{"ctrl+t": "selectAll"}
	m.applyKeymap(k)
	m.Update(key(tea.KeyCtrlT))
	if m.activeEditor().Buf.SelectedText() != "hello foo\n" {
		t.Fatal("editor should use the new binding")
	}
	saved, err := config.Load(m.cfg.Dir)
	if err != nil || saved.Keymap.Editor["ctrl+t"] != "selectAll" {
		t.Fatalf("keymap not saved: %v", err)
	}
}

func goFileOpen(t *testing.T) *Model {
	m, dir, _ := setup(t)
	path := filepath.Join(dir, "x.go")
	os.WriteFile(path, []byte("package x\n\nfunc Hello() {}\n"), 0o644)
	m.Open(path)
	m.View()
	return m
}

func moveWith(m *Model, x, y int, modifier string) {
	msg := mouseAt(x, y, tea.MouseActionMotion, tea.MouseButtonNone)
	msg.Ctrl, msg.Alt = modifier == "ctrl", modifier == "alt"
	m.Update(msg)
}

func TestHoldingCtrlOverAnIdentifierUnderlinesIt(t *testing.T) {
	m := goFileOpen(t)
	x, y := textCell(m, 7, 2)
	moveWith(m, x, y, "ctrl")
	if start, end, ok := m.activeEditor().Link(); !ok || start.Col != 5 || end.Col != 10 {
		t.Fatalf("link %v-%v %v, want Hello", start, end, ok)
	}
	moveWith(m, x, y, "")
	if _, _, ok := m.activeEditor().Link(); ok {
		t.Fatal("releasing ctrl should drop the underline")
	}
}

func TestDefinitionModifierIsAKeybinding(t *testing.T) {
	m := goFileOpen(t)
	delete(m.cfg.Keymap.Editor, "ctrl+click")
	m.cfg.Keymap.Editor["alt+click"] = "goToDefinition"
	x, y := textCell(m, 7, 2)
	moveWith(m, x, y, "ctrl")
	if _, _, ok := m.activeEditor().Link(); ok {
		t.Fatal("ctrl is no longer the modifier")
	}
	moveWith(m, x, y, "alt")
	if _, _, ok := m.activeEditor().Link(); !ok {
		t.Fatal("alt should now underline")
	}
}

func TestCtrlHoverOnAGoImportUnderlinesTheWholePath(t *testing.T) {
	m, dir, _ := setup(t)
	path := filepath.Join(dir, "x.go")
	os.WriteFile(path, []byte("package x\n\nimport (\n\t\"fmt\"\n\tstr \"github.com/a/b-c\"\n)\n"), 0o644)
	m.Open(path)
	m.View()
	x, y := textCell(m, 18, 4)
	moveWith(m, x, y, "ctrl")
	start, end, ok := m.activeEditor().Link()
	if !ok || start.Col != 6 || end.Col != 22 {
		t.Fatalf("link %v-%v %v, want the whole import path", start, end, ok)
	}
}

func TestSettingsPageHidesAndLocksTheTabs(t *testing.T) {
	m := openTwoTabs(t)
	active := m.tabs.Active
	m.Update(key(tea.KeyCtrlO))
	if strings.Contains(ansi.Strip(m.View()), "a.txt") {
		t.Fatal("tabs should be hidden on the settings page")
	}
	m.Update(key(tea.KeyCtrlW))
	m.Update(key(tea.KeyCtrlCloseBracket))
	if len(m.tabs.Editors) != 2 || m.tabs.Active != active {
		t.Fatalf("tab keys reached hidden tabs: %d tabs, active %d", len(m.tabs.Editors), m.tabs.Active)
	}
}
