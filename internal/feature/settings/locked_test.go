package settings

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"tie/config"
	"tie/internal/ui"
	"tie/internal/ui/icons"
)

const (
	initLuaLabel    = "init.lua"
	lockedGap       = "   "
	editorSection   = 1
	filesSection    = 3
	lockingInitLua  = "tie.opt.tabWidth = 2\ntie.opt.showHiddenFiles = true\ntie.keymap.set(\"editor\", \"ctrl+l\", \"lineEnd\")\n"
	lockedBindingAt = "Line end"
)

func openLocked(t *testing.T, section int) *Panel {
	t.Helper()
	dir := t.TempDir()

	if err := os.WriteFile(filepath.Join(dir, "init.lua"), []byte(lockingInitLua), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err := config.Load(dir)

	if err != nil || cfg.Init.Err != nil {
		t.Fatalf("load err %v, init.lua err %v", err, cfg.Init.Err)
	}

	p := New(cfg, nil)
	p.SelectSection(section)
	p.View(panelWidth, panelHeight, true)

	return p
}

func lineWith(t *testing.T, p *Panel, text string) string {
	t.Helper()

	for _, l := range screen(p) {
		if strings.Contains(l, text) {
			return l
		}
	}

	t.Fatalf("%q not on screen:\n%s", text, strings.Join(screen(p), "\n"))

	return ""
}

func selectLineWith(t *testing.T, p *Panel, text string) {
	t.Helper()

	for range len(screen(p)) {
		if strings.Contains(selectedLine(p), text) {
			return
		}

		press(p, key(tea.KeyDown))
	}

	t.Fatalf("no row with %q could be selected", text)
}

func TestInitLuaSettingShowsItsPlainValueAndAMutedInitLuaLabel(t *testing.T) {
	p := openLocked(t, editorSection)
	l := strings.TrimRight(lineWith(t, p, initLuaLabel), " ")

	if !strings.HasSuffix(l, " 2"+lockedGap+initLuaLabel) || strings.Contains(l, icons.UI().Dropdown) {
		t.Fatalf("locked tab width line %q", l)
	}
}

func TestInitLuaToggleShowsPlainOnWithoutArrows(t *testing.T) {
	p := openLocked(t, filesSection)
	l := strings.TrimRight(lineWith(t, p, initLuaLabel), " ")

	if !strings.HasSuffix(l, " on"+lockedGap+initLuaLabel) || strings.Contains(l, "‹") {
		t.Fatalf("locked toggle line %q", l)
	}
}

func TestKeysDoNothingOnAnInitLuaSetting(t *testing.T) {
	p := openLocked(t, editorSection)
	selectLineWith(t, p, initLuaLabel)

	for _, k := range []tea.KeyMsg{key(tea.KeyRight), key(tea.KeyLeft), key(tea.KeyEnter), key(tea.KeySpace)} {
		if press(p, k) || p.Settings().TabWidth != 2 {
			t.Fatalf("%s changed tab width to %d", k, p.Settings().TabWidth)
		}
	}

	if _, _, _, open := p.Dropdown(); open {
		t.Fatal("a locked setting opened its dropdown")
	}
}

func TestClicksDoNothingOnAnInitLuaSetting(t *testing.T) {
	p := openLocked(t, filesSection)

	for _, target := range []string{"on" + lockedGap, initLuaLabel} {
		if click(t, p, target) || !p.Settings().ShowHiddenFiles {
			t.Fatalf("clicking %q flipped the locked toggle", target)
		}
	}
}

func TestOtherSettingsStillChangeBesideAnInitLuaSetting(t *testing.T) {
	p := openLocked(t, filesSection)
	before := p.Settings().ShowIgnored

	if !click(t, p, "›") || p.Settings().ShowIgnored == before {
		t.Fatal("an unlocked toggle should still flip")
	}
}

func TestInitLuaKeybindingShowsItsKeyAndAMutedInitLuaLabel(t *testing.T) {
	p := openKeybindingsLocked(t)
	l := strings.TrimRight(lineWith(t, p, initLuaLabel), " ")

	if !strings.Contains(l, lockedBindingAt) || !strings.HasSuffix(l, ui.KeyLabel("ctrl+l")+lockedGap+initLuaLabel) {
		t.Fatalf("locked binding line %q", l)
	}
}

func TestClicksAndKeysDoNothingOnAnInitLuaKeybinding(t *testing.T) {
	p := openKeybindingsLocked(t)
	click(t, p, ui.KeyLabel("ctrl+l")+lockedGap)
	press(p, key(tea.KeyEnter))

	if p.Recording() || p.Keymap().Editor["ctrl+l"] != "lineEnd" {
		t.Fatalf("locked binding started recording or changed: %v", p.Keymap().Editor["ctrl+l"])
	}
}

func openKeybindingsLocked(t *testing.T) *Panel {
	t.Helper()
	p := openLocked(t, 0)
	p.SelectSection(p.SectionCount() - 1)
	p.View(panelWidth, panelHeight, true)

	for range panelHeight {
		if shows(p, lockedBindingAt+" ") && shows(p, "Line start") {
			return p
		}

		p.Update(tea.MouseMsg{Button: tea.MouseButtonWheelDown})
	}

	t.Fatalf("%q never scrolled into view", lockedBindingAt)

	return p
}

func TestPaletteOptionsLeaveOutInitLuaSettings(t *testing.T) {
	p := openLocked(t, editorSection)

	for _, option := range p.Options() {
		if option.Key == "tabWidth" || option.Key == "showHiddenFiles" {
			t.Fatalf("palette offers locked setting %q", option.Label)
		}
	}
}

func TestRecordingAnInitLuaKeyKeepsBothBindings(t *testing.T) {
	p := openKeybindingsLocked(t)
	click(t, p, "Line start")

	if !p.Recording() {
		t.Fatal("clicking Line start should start recording")
	}

	press(p, key(tea.KeyCtrlL))
	editor := p.Keymap().Editor

	if editor["ctrl+l"] != "lineEnd" || editor["home"] != "lineStart" {
		t.Fatalf("ctrl+l %q, home %q", editor["ctrl+l"], editor["home"])
	}
}
