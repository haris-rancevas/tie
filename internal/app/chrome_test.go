package app

import (
	"ide/config"
	"ide/internal/icons"

	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
)

func screenLines(m *Model) []string { return strings.Split(ansi.Strip(m.View()), "\n") }

func TestHoveringAMenuTitleHighlightsIt(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(termenv.Ascii)
	m, _, _ := setup(t)
	before := m.menuBarView()
	m.Update(mouseAt(2, 0, tea.MouseActionMotion, tea.MouseButtonNone))
	if m.menuBarView() == before {
		t.Fatal("hovered title should be highlighted")
	}
}

func TestGapShowsAResizeHandleThatLightsUpOnHover(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(termenv.Ascii)
	m := openA(t)
	handleX := m.sidebarWidth() + 1
	line := []rune(screenLines(m)[editorY(2)])
	if line[handleX] != '│' {
		t.Fatalf("no handle at column %d: %q", handleX, string(line))
	}
	before := m.View()
	m.Update(mouseAt(handleX, editorY(2), tea.MouseActionMotion, tea.MouseButtonNone))
	if m.View() == before {
		t.Fatal("hovering the handle should highlight it")
	}
}
func TestSidebarStartsWithAFilesLabel(t *testing.T) {
	m, _, _ := setup(t)
	lines := screenLines(m)
	if !strings.Contains(lines[bodyTop], "Files ") || strings.Contains(lines[bodyTop], "─") || strings.TrimSpace(lines[bodyTop+1]) != "│" {
		t.Fatalf("label row %q followed by %q", lines[bodyTop], lines[bodyTop+1])
	}
}

func TestFooterIsQuietText(t *testing.T) {
	m := openA(t)
	m.Update(tea.WindowSizeMsg{Width: 140, Height: 20})
	line := statusLine(m)
	if !strings.Contains(line, "a.txt  Ln 1, Col 1") {
		t.Fatalf("status %q", line)
	}
	for _, clutter := range []string{"•", icons.UI().Settings, "UTF-8", "Palette"} {
		if strings.Contains(line, clutter) {
			t.Errorf("footer still shows %q", clutter)
		}
	}
}

func TestBarsHaveABlankRowBetweenThemAndTheBody(t *testing.T) {
	m := openA(t)
	lines := screenLines(m)
	for _, row := range []int{menuBarHeight, m.h - 2} {
		if strings.TrimSpace(lines[row]) != "" {
			t.Errorf("row %d should be blank: %q", row, lines[row])
		}
	}
}

func TestTabsShareTheHeaderRowWithTheMenus(t *testing.T) {
	m := openTwoTabs(t)
	top := screenLines(m)[0]
	if !strings.HasPrefix(strings.TrimSpace(top), "File    Edit    View    Go") || !strings.Contains(top, "a.txt") || !strings.Contains(top, "b.txt") {
		t.Fatalf("header %q", top)
	}
	if bar := screenLines(m)[1]; strings.Contains(bar, "━") {
		t.Fatalf("no accent bar under tabs: %q", bar)
	}
}

func TestDraggingTheGapResizesTheSidebar(t *testing.T) {
	m := openA(t)
	m.cfg.Dir = t.TempDir()
	before := m.sidebarWidth()
	gap := before + 1
	m.Update(mouseAt(gap, editorY(3), tea.MouseActionPress, tea.MouseButtonLeft))
	m.Update(mouseAt(gap+8, editorY(3), tea.MouseActionMotion, tea.MouseButtonLeft))
	m.Update(mouseAt(gap+8, editorY(3), tea.MouseActionRelease, tea.MouseButtonLeft))
	if m.sidebarWidth() != before+8 {
		t.Fatalf("width %d, want %d", m.sidebarWidth(), before+8)
	}
	saved, _ := config.Load(m.cfg.Dir)
	if saved.Settings.SidebarWidth != before+8 {
		t.Fatalf("saved width %d", saved.Settings.SidebarWidth)
	}
}

func TestFileMenuShowsShortcuts(t *testing.T) {
	m := openA(t)
	clickMenuTitle(t, m, "File")
	for _, line := range screenLines(m) {
		if strings.Contains(line, "Save") && strings.Contains(line, "ctrl+s") {
			return
		}
	}
	t.Fatalf("Save row lacks ctrl+s:\n%s", strings.Join(screenLines(m), "\n"))
}

func TestOpeningAFileRevealsItInTheTree(t *testing.T) {
	m, dir, _ := setup(t)
	path := filepath.Join(dir, "pkg", "deep", "x.txt")
	os.MkdirAll(filepath.Dir(path), 0o755)
	os.WriteFile(path, []byte("x\n"), 0o644)
	m.Open(path)
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 20})
	if m.tree.Active != path || m.tree.Nodes[m.tree.Cursor].Path != path {
		t.Fatalf("tree should reveal and mark %s", path)
	}
	if !strings.Contains(strings.Join(screenLines(m), "\n"), "x.txt") {
		t.Fatal("revealed file should be visible in the sidebar")
	}
}

func TestTabsScrollWithTheWheel(t *testing.T) {
	m, dir, _ := setup(t)
	for _, name := range []string{"one.txt", "two.txt", "three.txt", "four.txt", "five.txt", "six.txt"} {
		os.WriteFile(filepath.Join(dir, name), []byte("x\n"), 0o644)
		m.Open(filepath.Join(dir, name))
	}
	m.View()
	if strings.Contains(screenLines(m)[0], "one.txt") {
		t.Skip("all tabs fit; widen the test")
	}
	for range 10 {
		m.Update(mouseAt(m.tabsX()+2, 0, tea.MouseActionPress, tea.MouseButtonWheelUp))
	}
	if !strings.Contains(screenLines(m)[0], "one.txt") {
		t.Fatalf("wheel up should scroll back to the first tab: %q", screenLines(m)[0])
	}
}

func TestResizeHandleRunsFromTheMenuRowWithAGrip(t *testing.T) {
	m := openA(t)
	m.cfg.Settings.SidebarWidth = m.menusWidth() + paneGap
	m.Update(tea.WindowSizeMsg{Width: 140, Height: 20})
	column := ""
	for _, line := range screenLines(m)[:m.handleBottom()] {
		column += string([]rune(line)[m.handleX()])
	}
	resize, grip := icons.UI().Resize, icons.UI().Grip
	if !strings.HasPrefix(column, resize) || strings.Count(column, grip) != gripHeight {
		t.Fatalf("handle column %q", column)
	}
}

func TestPointerShapeFollowsWhatIsUnderTheMouse(t *testing.T) {
	m := openA(t)
	textX, textY := textCell(m, 0, 0)
	cases := []struct {
		x, y int
		want string
	}{
		{sidebarPadding + 1, treeY(0), pointerHand},
		{m.handleX(), editorY(2), pointerResize},
		{textX, textY, pointerText},
	}
	for _, c := range cases {
		m.Update(mouseAt(c.x, c.y, tea.MouseActionMotion, tea.MouseButtonNone))
		if m.pointer != c.want {
			t.Errorf("at %d,%d pointer %q, want %q", c.x, c.y, m.pointer, c.want)
		}
	}
}

func TestPaletteButtonInTheFilesHeaderOpensThePalette(t *testing.T) {
	m := openA(t)
	if !strings.Contains(screenLines(m)[bodyTop], icons.UI().Palette) {
		t.Fatalf("header %q lacks the palette button", screenLines(m)[bodyTop])
	}
	m.Update(click(m.paletteButtonX(), bodyTop))
	if m.palette == nil {
		t.Fatal("clicking the button should open the palette")
	}
}
