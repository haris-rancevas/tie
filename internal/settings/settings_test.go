package settings

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"ide/config"
)

const panelWidth, panelHeight = 32, 60

func open(t *testing.T) *Panel {
	t.Helper()
	p := New(config.Default(), map[string][]string{"syntaxThemes": {"auto", "dracula", "monokai"}, "themes": {"default", "dark", "light"}})
	p.View(panelWidth, panelHeight, true)
	return p
}

func screen(p *Panel) []string {
	return strings.Split(ansi.Strip(p.View(panelWidth, panelHeight, true)), "\n")
}

func shows(p *Panel, text string) bool { return strings.Contains(strings.Join(screen(p), "\n"), text) }

func click(t *testing.T, p *Panel, text string) bool {
	t.Helper()
	for y, line := range screen(p) {
		if i := strings.Index(line, text); i >= 0 {
			x := len([]rune(line[:i]))
			return p.Update(tea.MouseMsg{X: x, Y: y, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
		}
	}
	t.Fatalf("%q not on screen:\n%s", text, strings.Join(screen(p), "\n"))
	return false
}

func press(p *Panel, keys ...tea.KeyMsg) (changed bool) {
	for _, k := range keys {
		changed = p.Update(k) || changed
		p.View(panelWidth, panelHeight, true)
	}
	return changed
}

func key(k tea.KeyType) tea.KeyMsg { return tea.KeyMsg{Type: k} }

func TestOneListWithGroupLabelsInsteadOfTabs(t *testing.T) {
	p := open(t)
	for _, want := range []string{"Appearance", "Theme", "‹ default ›", "Editor", "Tab width", "‹ 4 ›", "Files", "Global keys"} {
		if !shows(p, want) {
			t.Errorf("missing %q", want)
		}
	}
	for _, gone := range []string{"[ Save ]", "[ Cancel ]", "│"} {
		if shows(p, gone) {
			t.Errorf("still shows %q", gone)
		}
	}
}

func TestOnlyTheSelectedSettingShowsItsDescription(t *testing.T) {
	p := open(t)
	if !shows(p, "Colors for the whole editor") || shows(p, "How many columns") {
		t.Fatal("only the first setting's description should show")
	}
	press(p, key(tea.KeyDown), key(tea.KeyDown))
	if shows(p, "Colors for the whole editor") || !shows(p, "How many columns") {
		t.Fatal("description should follow the selection across groups")
	}
}

func TestRightArrowChangesTheValueImmediately(t *testing.T) {
	p := open(t)
	if !press(p, key(tea.KeyRight)) || p.Settings().Theme != "dark" {
		t.Fatalf("theme %q", p.Settings().Theme)
	}
}

func TestToggleShowsOnOff(t *testing.T) {
	p := open(t)
	before := p.Settings().ShowHiddenFiles
	for !strings.Contains(selectedLine(p), "Show hidden") {
		press(p, key(tea.KeyDown))
	}
	press(p, key(tea.KeySpace))
	want := map[bool]string{true: "‹ on ›", false: "‹ off ›"}[!before]
	if p.Settings().ShowHiddenFiles == before || !strings.Contains(selectedLine(p), want) {
		t.Fatalf("toggle not flipped: %q", selectedLine(p))
	}
}

func selectedLine(p *Panel) string { return screen(p)[p.selectedLineIndex()] }

func TestClickingTheArrowsChangesTheValue(t *testing.T) {
	p := open(t)
	if !click(t, p, "›") || p.Settings().Theme != "dark" {
		t.Fatalf("› should pick the next theme, got %q", p.Settings().Theme)
	}
	click(t, p, "‹")
	if p.Settings().Theme != "default" {
		t.Fatalf("‹ should go back, got %q", p.Settings().Theme)
	}
}

func TestEscCloses(t *testing.T) {
	p := open(t)
	press(p, key(tea.KeyEsc))
	if !p.Closed() {
		t.Fatal("esc should close the panel")
	}
}

func TestSelectionScrollsIntoView(t *testing.T) {
	p := open(t)
	for range 40 {
		p.Update(key(tea.KeyDown))
	}
	lines := strings.Split(ansi.Strip(p.View(panelWidth, 8, true)), "\n")
	if len(lines) != 8 || p.selectedLineIndex() >= 8 {
		t.Fatalf("selected line %d not inside 8 rows", p.selectedLineIndex())
	}
}

func TestRecordingANewKeybinding(t *testing.T) {
	p := open(t)
	click(t, p, "goToDefinition")
	press(p, key(tea.KeyEnter))
	if !p.Recording() || !shows(p, "Press a key") {
		t.Fatal("enter should start recording")
	}
	if !press(p, key(tea.KeyCtrlT)) {
		t.Fatal("recording should report a change")
	}
	global := p.Keymap().Global
	if global["ctrl+t"] != "goToDefinition" || global["ctrl+d"] != "" {
		t.Fatalf("global keymap %v", global)
	}
}

func TestClickBindingCyclesItsModifier(t *testing.T) {
	p := open(t)
	click(t, p, "goToDefinition")
	for !strings.Contains(selectedLine(p), "ctrl+click") {
		press(p, key(tea.KeyDown))
	}
	if !press(p, key(tea.KeyRight)) || p.Keymap().Editor["alt+click"] != "goToDefinition" || p.Keymap().Editor["ctrl+click"] != "" {
		t.Fatalf("editor keymap %v", p.Keymap().Editor)
	}
}
