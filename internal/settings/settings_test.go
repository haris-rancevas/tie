package settings

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"ide/config"
)

func open(t *testing.T) *Dialog {
	t.Helper()
	d := New(config.Default(), map[string][]string{"syntaxThemes": {"auto", "dracula", "monokai"}, "themes": {"dark", "light"}})
	d.SetBounds(0, 0, 100, 30)
	d.View()
	return d
}

func screen(d *Dialog) []string { return strings.Split(ansi.Strip(d.View()), "\n") }

func click(t *testing.T, d *Dialog, text string) {
	t.Helper()
	for y, line := range screen(d) {
		if i := strings.Index(line, text); i >= 0 {
			x := len([]rune(line[:i])) + len([]rune(text))/2
			d.Update(tea.MouseMsg{X: x, Y: y, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
			d.View()
			return
		}
	}
	t.Fatalf("%q not on screen:\n%s", text, strings.Join(screen(d), "\n"))
}

func press(d *Dialog, keys ...tea.KeyMsg) {
	for _, k := range keys {
		d.Update(k)
		d.View()
	}
}

func key(k tea.KeyType) tea.KeyMsg { return tea.KeyMsg{Type: k} }

func typed(s string) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)} }

func shows(d *Dialog, text string) bool { return strings.Contains(strings.Join(screen(d), "\n"), text) }

func TestShowsCategoriesSettingsAndButtons(t *testing.T) {
	d := open(t)
	if !shows(d, "Theme") || !shows(d, "‹ charm ›") || !shows(d, "‹ auto ›") {
		t.Fatal("Appearance comes first with the theme pickers")
	}
	click(t, d, "Editor")
	for _, want := range []string{"Appearance", "Editor", "Files", "Layout", "Git", "Keybindings",
		"Tab width", "How many columns a tab character takes up.", "‹ 4 ›", "‹ 400 ms ›",
		"[ User ]", "[ Save ]", "[ Cancel ]"} {
		if !shows(d, want) {
			t.Errorf("missing %q", want)
		}
	}
}

func TestKeyboardToggleAndSave(t *testing.T) {
	d := open(t)
	press(d, key(tea.KeyDown), key(tea.KeyDown), key(tea.KeyTab), key(tea.KeySpace))
	if !shows(d, "[x]") {
		t.Fatal("space should toggle Show hidden files")
	}
	press(d, key(tea.KeyCtrlS))
	if !d.Done() || !d.Saved() || !d.Settings().ShowHiddenFiles {
		t.Fatal("ctrl+s should save the change")
	}
}

func TestMouseChangesValuesAndSaves(t *testing.T) {
	d := open(t)
	click(t, d, "Editor")
	click(t, d, "›")
	if !shows(d, "‹ 8 ›") {
		t.Fatal("clicking › should pick the next tab width")
	}
	click(t, d, "Files")
	click(t, d, "[ ]")
	click(t, d, "[ Save ]")
	if !d.Saved() || d.Settings().TabWidth != 8 || !d.Settings().ShowHiddenFiles {
		t.Fatalf("saved settings %+v", d.Settings())
	}
}

func TestClosingWithChangesAsksFirst(t *testing.T) {
	d := open(t)
	click(t, d, "›")
	press(d, key(tea.KeyEsc))
	if d.Done() || !shows(d, "[ Discard ]") {
		t.Fatal("esc with unsaved changes should offer Save / Discard / Cancel")
	}
	click(t, d, "[ Discard ]")
	if !d.Done() || d.Saved() {
		t.Fatal("discard closes without saving")
	}
}

func TestEscWithoutChangesCloses(t *testing.T) {
	d := open(t)
	press(d, key(tea.KeyEsc))
	if !d.Done() || d.Saved() {
		t.Fatal("esc should close")
	}
}

func TestSearchJumpsToSetting(t *testing.T) {
	d := open(t)
	press(d, typed("/"), typed("refresh"), key(tea.KeyEnter))
	if !shows(d, "How often file and line changes are re-read from git.") {
		t.Fatal("search should open the Git category")
	}
	press(d, key(tea.KeyRight))
	if !shows(d, "‹ 10000 ms ›") {
		t.Fatal("the found setting should be selected")
	}
}

func TestRecordingANewKeybinding(t *testing.T) {
	d := open(t)
	click(t, d, "Keybindings")
	if !shows(d, "Key") || !shows(d, "Action") || !shows(d, "Context") {
		t.Fatal("keybinding table header missing")
	}
	click(t, d, "goToDefinition")
	press(d, key(tea.KeyEnter))
	if !shows(d, "Press the new key for goToDefinition") {
		t.Fatal("enter should start recording")
	}
	press(d, key(tea.KeyCtrlT))
	press(d, key(tea.KeyCtrlS))
	global := d.Keymap().Global
	if global["ctrl+t"] != "goToDefinition" || global["ctrl+d"] != "" {
		t.Fatalf("global keymap %v", global)
	}
}

func TestThemePickerCycles(t *testing.T) {
	d := open(t)
	click(t, d, "›")
	click(t, d, "[ Save ]")
	if d.Settings().Theme != "light" {
		t.Fatalf("theme %q", d.Settings().Theme)
	}
}
