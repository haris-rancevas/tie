package window_test

import (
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
	"tie/internal/ui/icons"
)

func TestSettingsDropdownOverlaysWithoutBreakingLines(t *testing.T) {
	m := testkit.OpenA(t)
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	m.Update(testkit.Key(tea.KeyCtrlO))
	m.Update(testkit.Key(tea.KeyDown))
	m.Update(testkit.Key(tea.KeyEnter))
	view := m.View()

	lines := strings.Split(view, "\n")

	if len(lines) != 30 || !strings.Contains(ansi.Strip(view), "abap") {
		t.Fatalf("dropdown should overlay the screen:\n%s", ansi.Strip(view))
	}

	for i, line := range lines {
		if w := lipgloss.Width(line); w != 100 {
			t.Fatalf("line %d is %d wide", i, w)
		}
	}
}

func TestSettingsOpenAsAModalOverTheAppAndEscClosesIt(t *testing.T) {
	m := testkit.OpenSettingsModal(t)
	screen := testkit.ScreenText(m)

	for _, want := range []string{"File", "Settings", "Keybindings", "Syntax theme", "🭽", "🭼"} {
		if !strings.Contains(screen, want) {
			t.Errorf("missing %q:\n%s", want, screen)
		}
	}

	m.Update(testkit.Key(tea.KeyEsc))

	if m.Settings != nil || strings.Contains(testkit.ScreenText(m), "Keybindings") {
		t.Fatal("esc should close the modal")
	}
}

func TestClickingASectionInTheModalShowsIt(t *testing.T) {
	m := testkit.OpenSettingsModal(t)
	x, y := testkit.LinkCell(t, m, "Editor")
	m.Update(testkit.Click(x, y))

	if !strings.Contains(testkit.ScreenText(m), "Tab width") {
		t.Fatal("clicking Editor should show its settings")
	}

	m.Update(testkit.Click(x, y+len(m.Cfg.Schema.Categories)))
	m.View()

	if m.Settings == nil {
		t.Fatal("clicking empty space inside the modal keeps it open")
	}
}

func TestModalHeaderAndOutsideClicksClose(t *testing.T) {
	m := testkit.OpenSettingsModal(t)
	testkit.ClickText(t, m, icons.UI().Back+"  Settings")

	if m.Settings != nil {
		t.Fatal("clicking the header should close settings")
	}

	m = testkit.OpenSettingsModal(t)
	active := m.Docs.Tabs.Index()
	m.Update(testkit.Click(m.TabsX()+2, 0))

	if m.Settings != nil || m.Docs.Tabs.Index() != active {
		t.Fatal("a click outside the modal closes it without reaching the tabs")
	}
}

func TestSettingsModalLocksTheTabs(t *testing.T) {
	m := testkit.OpenSettingsModal(t)
	active := m.Docs.Tabs.Index()
	m.Update(testkit.Key(tea.KeyCtrlW))
	m.Update(testkit.Key(tea.KeyCtrlCloseBracket))

	if len(m.Docs.Tabs.Documents()) != 2 || m.Docs.Tabs.Index() != active {
		t.Fatalf("tab keys reached the app behind the modal: %d tabs, active %d", len(m.Docs.Tabs.Documents()), m.Docs.Tabs.Index())
	}
}

func screenRows(t *testing.T, m *routing.Model, size tea.WindowSizeMsg) []string {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("settings at %dx%d panicked: %v", size.Width, size.Height, r)
		}
	}()
	view := ansi.Strip(m.View())

	if view == "" {
		return nil
	}

	return strings.Split(view, "\n")
}

func resizeAndCheckRows(t *testing.T, m *routing.Model, width, height int) []string {
	t.Helper()
	size := tea.WindowSizeMsg{Width: width, Height: height}
	m.Update(size)
	rows := screenRows(t, m, size)

	if len(rows) != height {
		t.Fatalf("settings at %dx%d drew %d rows", width, height, len(rows))
	}

	return rows
}

var tinyHeights = []int{6, 3, 2, 1, 0}

func TestSettingsSurviveATinyTerminalAndRecover(t *testing.T) {
	m := testkit.OpenA(t)
	m.Update(testkit.Key(tea.KeyCtrlO))

	for _, height := range tinyHeights {
		resizeAndCheckRows(t, m, 80, height)
	}

	rows := resizeAndCheckRows(t, m, 80, 40)
	screen := strings.Join(rows, "\n")

	for _, want := range []string{"Settings", "Keybindings", "Syntax theme"} {
		if !strings.Contains(screen, want) {
			t.Errorf("settings should show %q after growing back:\n%s", want, screen)
		}
	}
}

var smallNarrowSizes = []tea.WindowSizeMsg{{Width: 14, Height: 5}, {Width: 30, Height: 8}}

func TestSettingsSurviveSmallNarrowTerminals(t *testing.T) {
	for _, size := range smallNarrowSizes {
		m := testkit.OpenA(t)
		m.Update(testkit.Key(tea.KeyCtrlO))
		resizeAndCheckRows(t, m, size.Width, size.Height)
		m.Update(testkit.Key(tea.KeyDown))
		resizeAndCheckRows(t, m, size.Width, size.Height)
	}
}

func TestApplyingSettingsUpdatesUIAndSavesFile(t *testing.T) {
	m := testkit.OpenA(t)
	m.Cfg.Dir = t.TempDir()
	changed := m.Cfg.Settings
	width := m.MinSidebarWidth() + 5
	changed.SidebarWidth = width
	changed.ShowHiddenFiles = true
	os.WriteFile(filepath.Join(m.Root, ".hidden"), nil, 0o644)
	m.ApplySettings(changed)

	if m.EditorX() != width+window.PaneGap || !strings.Contains(strings.Join(testkit.ScreenLines(m), "\n"), ".hidden") {
		t.Fatal("settings not applied to the UI")
	}

	saved, err := config.Load(m.Cfg.Dir)

	if err != nil || saved.Settings.SidebarWidth != width {
		t.Fatalf("settings not saved: %v", err)
	}
}

func TestSavedKeybindingsApplyToEditorTreeAndFile(t *testing.T) {
	m := testkit.OpenA(t)
	m.Cfg.Dir = t.TempDir()
	k := m.Cfg.Keymap
	k.Editor = map[string]string{"ctrl+t": "selectAll"}
	m.ApplyKeymap(k)
	m.Update(testkit.Key(tea.KeyCtrlT))

	if m.Docs.Current().Buf.SelectedText() != "hello foo\n" {
		t.Fatal("editor should use the new binding")
	}

	saved, err := config.Load(m.Cfg.Dir)

	if err != nil || saved.Keymap.Editor["ctrl+t"] != "selectAll" {
		t.Fatalf("keymap not saved: %v", err)
	}
}
