package window_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"

	"tie/config"
	"tie/internal/app/internal/routing"
	"tie/internal/app/internal/testkit"
	"tie/internal/app/internal/window"
	"tie/internal/ui"
	"tie/internal/ui/icons"
)

func TestHoveringAMenuTitleHighlightsIt(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(termenv.Ascii)
	m, _, _ := testkit.Setup(t)
	before := m.MenuBarView()
	m.Update(testkit.MouseAt(2, 0, tea.MouseActionMotion, tea.MouseButtonNone))

	if m.MenuBarView() == before {
		t.Fatal("hovered title should be highlighted")
	}
}

func TestGapShowsAResizeHandleThatLightsUpOnHover(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(termenv.Ascii)
	m := testkit.OpenA(t)
	handleX := m.SidebarWidth() + 1
	line := []rune(testkit.ScreenLines(m)[testkit.EditorY(2)])

	if line[handleX] != '│' {
		t.Fatalf("no handle at column %d: %q", handleX, string(line))
	}

	before := m.View()
	m.Update(testkit.MouseAt(handleX, testkit.EditorY(2), tea.MouseActionMotion, tea.MouseButtonNone))

	if m.View() == before {
		t.Fatal("hovering the handle should highlight it")
	}
}

func TestSidebarIsLabelledWithTheOpenedFolder(t *testing.T) {
	m, dir, _ := testkit.Setup(t)
	lines := testkit.ScreenLines(m)

	if !strings.Contains(lines[window.BodyTop], filepath.Base(dir)+" ") || strings.Contains(lines[window.BodyTop], "Explorer") || strings.Contains(lines[window.BodyTop], "─") || strings.TrimSpace(lines[window.BodyTop+1]) != "│" {
		t.Fatalf("label row %q followed by %q", lines[window.BodyTop], lines[window.BodyTop+1])
	}
}

func TestFooterIsQuietText(t *testing.T) {
	m := testkit.OpenA(t)
	m.Update(tea.WindowSizeMsg{Width: 140, Height: 20})
	line := testkit.StatusLine(m)

	if strings.Contains(line, "1:1") || strings.Contains(line, "plaintext") {
		t.Fatalf("status %q", line)
	}

	for _, clutter := range []string{"•", icons.UI().Settings, "UTF-8", "Palette"} {
		if strings.Contains(line, clutter) {
			t.Errorf("footer still shows %q", clutter)
		}
	}
}

func TestBarsHaveABlankRowBetweenThemAndTheBody(t *testing.T) {
	m := testkit.OpenA(t)
	lines := testkit.ScreenLines(m)

	for _, row := range []int{window.MenuBarHeight, m.H - 2} {
		if strings.TrimSpace(strings.ReplaceAll(lines[row], icons.UI().Resize, "")) != "" {
			t.Errorf("row %d should be blank: %q", row, lines[row])
		}
	}
}

func TestTabsShareTheHeaderRowWithTheMenus(t *testing.T) {
	m := testkit.OpenTwoTabs(t)
	top := testkit.ScreenLines(m)[0]

	if !strings.HasPrefix(strings.TrimSpace(top), "File    Edit    View    Go") || !strings.Contains(top, "a.txt") || !strings.Contains(top, "b.txt") {
		t.Fatalf("header %q", top)
	}

	if bar := testkit.ScreenLines(m)[1]; strings.Contains(bar, "━") {
		t.Fatalf("no accent bar under tabs: %q", bar)
	}
}

func TestDraggingTheGapResizesTheSidebar(t *testing.T) {
	m := testkit.OpenA(t)
	m.Cfg.Dir = t.TempDir()
	before := m.SidebarWidth()
	const dragStep = 4
	gap := before + 1
	m.Update(testkit.MouseAt(gap, testkit.EditorY(3), tea.MouseActionPress, tea.MouseButtonLeft))
	m.Update(testkit.MouseAt(gap+dragStep, testkit.EditorY(3), tea.MouseActionMotion, tea.MouseButtonLeft))
	m.Update(testkit.MouseAt(gap+dragStep, testkit.EditorY(3), tea.MouseActionRelease, tea.MouseButtonLeft))

	if m.SidebarWidth() != before+dragStep {
		t.Fatalf("width %d, want %d", m.SidebarWidth(), before+dragStep)
	}

	saved, _ := config.Load(m.Cfg.Dir)

	if saved.Settings.SidebarWidth != before+dragStep {
		t.Fatalf("saved width %d", saved.Settings.SidebarWidth)
	}
}

func TestFileMenuShowsShortcuts(t *testing.T) {
	m := testkit.OpenA(t)
	clickMenuTitle(t, m, "File")

	for _, line := range testkit.ScreenLines(m) {
		if strings.Contains(line, "Save") && strings.Contains(line, "ctrl+s") {
			return
		}
	}

	t.Fatalf("Save row lacks ctrl+s:\n%s", strings.Join(testkit.ScreenLines(m), "\n"))
}

func TestOpeningAFileRevealsItInTheTree(t *testing.T) {
	m, dir, _ := testkit.Setup(t)
	path := filepath.Join(dir, "pkg", "deep", "x.txt")
	os.MkdirAll(filepath.Dir(path), 0o755)
	os.WriteFile(path, []byte("x\n"), 0o644)
	m.Session.Open(path)
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 20})

	if sidebar := m.Tree.View(); !strings.Contains(sidebar, "x.txt") || !strings.Contains(sidebar, "deep") {
		t.Fatalf("opening %s should reveal its parent and file in the sidebar:\n%s", path, sidebar)
	}
}

func TestTabsScrollWithTheWheel(t *testing.T) {
	m, dir, _ := testkit.Setup(t)

	for _, name := range []string{"one.txt", "two.txt", "three.txt", "four.txt", "five.txt", "six.txt"} {
		os.WriteFile(filepath.Join(dir, name), []byte("x\n"), 0o644)
		m.Session.Open(filepath.Join(dir, name))
	}

	m.View()

	if strings.Contains(testkit.ScreenLines(m)[0], "one.txt") {
		t.Skip("all tabs fit; widen the test")
	}

	for range 50 {
		m.Update(testkit.MouseAt(m.TabsX()+2, 0, tea.MouseActionPress, tea.MouseButtonWheelUp))
	}

	if !strings.Contains(testkit.ScreenLines(m)[0], "one.txt") {
		t.Fatalf("wheel up should scroll back to the first tab: %q", testkit.ScreenLines(m)[0])
	}
}

func TestResizeHandleRunsFromTheMenuRowWithAGrip(t *testing.T) {
	m := testkit.OpenA(t)
	m.Cfg.Settings.SidebarWidth = m.MinSidebarWidth()
	m.Update(tea.WindowSizeMsg{Width: 140, Height: 20})
	column := ""

	for _, line := range testkit.ScreenLines(m)[:m.HandleBottom()] {
		column += string([]rune(line)[m.HandleX()])
	}

	resize, grip := icons.UI().Resize, icons.UI().Grip

	if !strings.HasPrefix(column, resize) || strings.Count(column, grip) != 3 {
		t.Fatalf("handle column %q", column)
	}
}

func TestPointerShapeFollowsWhatIsUnderTheMouse(t *testing.T) {
	m := testkit.OpenA(t)
	textX, textY := testkit.TextCell(m, 0, 0)
	cases := []struct {
		x, y int
		want string
	}{
		{window.SidebarPadding + 1, testkit.TreeY(0), ui.PointerHand},
		{m.HandleX(), testkit.EditorY(2), ui.PointerResize},
		{textX, textY, ui.PointerText},
	}

	for _, c := range cases {
		m.Update(testkit.MouseAt(c.x, c.y, tea.MouseActionMotion, tea.MouseButtonNone))

		if m.Pointer != c.want {
			t.Errorf("at %d,%d pointer %q, want %q", c.x, c.y, m.Pointer, c.want)
		}
	}
}

func TestPaletteButtonInTheMenuRowOpensThePalette(t *testing.T) {
	m := testkit.OpenA(t)
	top := testkit.ScreenLines(m)[0]

	if !strings.Contains(top, "Go") || strings.Index(top, icons.UI().Palette) < strings.Index(top, "Go") {
		t.Fatalf("menu row %q should carry the palette button after the menus", top)
	}

	at := strings.Index(top, icons.UI().Palette)
	m.Update(testkit.Click(ansi.StringWidth(top[:at]), 0))

	if m.Palette == nil {
		t.Fatal("clicking the button should open the palette")
	}
}

func TestSidebarCannotShrinkPastThePaletteButton(t *testing.T) {
	m := testkit.OpenA(t)
	m.Cfg.Settings.SidebarWidth = 1
	m.Update(tea.WindowSizeMsg{Width: 140, Height: 20})

	top := testkit.ScreenLines(m)[0]
	_, after, found := strings.Cut(top, "Go")

	if !found || !strings.HasPrefix(after, "      "+icons.UI().Palette) {
		t.Fatalf("expected space between the last title and the palette, got %q", top)
	}
}

func TestPaletteButtonFollowsTheSidebarEdge(t *testing.T) {
	m := testkit.OpenA(t)

	for _, width := range []int{m.MinSidebarWidth(), m.MinSidebarWidth() + 12} {
		m.Cfg.Settings.SidebarWidth = width
		m.Update(tea.WindowSizeMsg{Width: 140, Height: 20})
		top, header := []rune(testkit.ScreenLines(m)[0]), []rune(testkit.ScreenLines(m)[window.BodyTop])

		if string(top[width-1-window.SidebarEdgeMargin]) != icons.UI().Palette || strings.TrimSpace(string(header[width-1-window.SidebarEdgeMargin:width])) != "" {
			t.Fatalf("width %d: the palette button sits at the sidebar edge, with nothing below it:\n%s\n%s", width, string(top), string(header))
		}
	}
}

func TestLongFolderNameIsCutToFitTheSidebar(t *testing.T) {
	dir := filepath.Join(t.TempDir(), strings.Repeat("a-very-long-project-name-", 4))
	os.MkdirAll(dir, 0o755)
	m := routing.New(dir, &testkit.FakeClip{}, config.Default())
	t.Cleanup(m.Close)
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 20})
	header, _, _ := strings.Cut(testkit.ScreenLines(m)[window.BodyTop], "│")

	if !strings.Contains(header, "…") {
		t.Fatalf("header %q", header)
	}
}

func TestITermIsAskedForPointersByTheX11NamesItKnows(t *testing.T) {
	m, _, _ := testkit.Setup(t)
	m.UseX11PointerNames()
	m.Update(tea.MouseMsg{X: window.SidebarPadding + 1, Y: testkit.TreeY(0), Action: tea.MouseActionMotion})

	if !strings.HasSuffix(m.View(), ansi.SetPointerShape("hand2")) {
		t.Fatal("a clickable row asks iTerm2 for hand2")
	}
}
