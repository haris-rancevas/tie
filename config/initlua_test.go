package config

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

const notApplied = "(init.lua not applied)"

func loadWithInit(t *testing.T, script string) *Config {
	t.Helper()
	dir := t.TempDir()
	writeConfigFile(t, dir, initFile, script)
	c, err := Load(dir)

	if err != nil {
		t.Fatalf("Load failed because of init.lua: %v", err)
	}

	return c
}

func writeConfigFile(t *testing.T, dir, name, content string) {
	t.Helper()
	path := filepath.Join(dir, name)

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func assertNotApplied(t *testing.T, c *Config, wants ...string) {
	t.Helper()

	if c.Init.Err == nil {
		t.Fatalf("init.lua error missing")
	}

	message := c.Init.Err.Error()

	for _, want := range append(wants, notApplied) {
		if !strings.Contains(message, want) {
			t.Errorf("error %q lacks %q", message, want)
		}
	}

	builtin := Builtin()

	if c.Settings.TabWidth != builtin.Settings.TabWidth || c.Keymap.Editor["ctrl+l"] != builtin.Keymap.Editor["ctrl+l"] {
		t.Errorf("init.lua partly applied: tabWidth %d, ctrl+l %q", c.Settings.TabWidth, c.Keymap.Editor["ctrl+l"])
	}
}

func TestInitLuaSetsTabWidth(t *testing.T) {
	c := loadWithInit(t, `tie.opt.tabWidth = 2`)

	if c.Init.Err != nil || c.Settings.TabWidth != 2 {
		t.Fatalf("tabWidth %d, err %v", c.Settings.TabWidth, c.Init.Err)
	}
}

func TestInitLuaRunsAfterSettingsJSON(t *testing.T) {
	dir := t.TempDir()
	writeConfigFile(t, dir, "settings.json", `{"tabWidth": 8, "wordWrap": true}`)
	writeConfigFile(t, dir, initFile, `tie.opt.tabWidth = 2`)
	c, err := Load(dir)

	if err != nil {
		t.Fatal(err)
	}

	if c.Settings.TabWidth != 2 || !c.Settings.WordWrap {
		t.Fatalf("tabWidth %d, wordWrap %v", c.Settings.TabWidth, c.Settings.WordWrap)
	}
}

func TestInitLuaSetsANestedSettingKeepingItsOtherFields(t *testing.T) {
	c := loadWithInit(t, `tie.opt.statusBar = {left = {"branch", "problems"}}`)

	if !slices.Equal(c.Settings.StatusBar.Left, []string{"branch", "problems"}) {
		t.Fatalf("statusBar.left %v, err %v", c.Settings.StatusBar.Left, c.Init.Err)
	}

	if !slices.Equal(c.Settings.StatusBar.Right, Builtin().Settings.StatusBar.Right) {
		t.Fatalf("statusBar.right changed to %v", c.Settings.StatusBar.Right)
	}
}

func TestInitLuaKeymapSetBindsAKey(t *testing.T) {
	c := loadWithInit(t, `tie.keymap.set("editor", "ctrl+l", "lineEnd")`)

	if c.Init.Err != nil || c.Keymap.Editor["ctrl+l"] != "lineEnd" {
		t.Fatalf("ctrl+l %q, err %v", c.Keymap.Editor["ctrl+l"], c.Init.Err)
	}
}

func TestInitLuaMistakesNameTheProblemAndApplyNothing(t *testing.T) {
	cases := []struct{ name, script, want string }{
		{"unknown scope", `tie.keymap.set("sidebar", "ctrl+l", "lineEnd")`, "sidebar"},
		{"unknown action", `tie.keymap.set("editor", "ctrl+l", "flyAway")`, "flyAway"},
		{"unknown setting key", `tie.opt.tabWidht = 2`, "tabWidht"},
		{"wrong setting type", `tie.opt.tabWidth = "wide"`, "tabWidth"},
		{"wrong nested type", `tie.opt.statusBar = {left = 3}`, "left"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := loadWithInit(t, "tie.opt.tabWidth = 2\ntie.keymap.set(\"editor\", \"ctrl+l\", \"lineEnd\")\n"+tc.script)

			assertNotApplied(t, c, tc.want)
		})
	}
}

func TestInitLuaRuntimeErrorShowsFileAndLineAndAppliesNothing(t *testing.T) {
	c := loadWithInit(t, "tie.opt.tabWidth = 2\ntie.keymap.set(\"editor\", \"ctrl+l\", \"lineEnd\")\nlocal x = nil + 1\n")

	assertNotApplied(t, c, "init.lua:3:")
}

func TestInitLuaSyntaxErrorAppliesNothing(t *testing.T) {
	c := loadWithInit(t, "tie.opt.tabWidth = 2\ntie.opt.wordWrap = = true\n")

	assertNotApplied(t, c, "init.lua")
}

func TestInitLuaRequireLoadsFromTheLuaFolder(t *testing.T) {
	dir := t.TempDir()
	writeConfigFile(t, dir, filepath.Join("lua", "indent.lua"), `tie.opt.tabWidth = 3`)
	writeConfigFile(t, dir, initFile, `require("indent")`)

	c, err := Load(dir)

	if err != nil {
		t.Fatal(err)
	}

	if c.Init.Err != nil || c.Settings.TabWidth != 3 {
		t.Fatalf("tabWidth %d, err %v", c.Settings.TabWidth, c.Init.Err)
	}
}

func TestInitLuaHasNoFileOrProcessAccess(t *testing.T) {
	for _, name := range []string{"io", "os", "dofile", "loadfile", "package.loadlib"} {
		t.Run(name, func(t *testing.T) {
			c := loadWithInit(t, "assert("+name+" == nil, \"present\")\ntie.opt.tabWidth = 2")

			if c.Init.Err != nil || c.Settings.TabWidth != 2 {
				t.Fatalf("%s reachable: %v", name, c.Init.Err)
			}
		})
	}
}

func TestInitLuaEndlessLoopStopsWithinTheTimeout(t *testing.T) {
	started := time.Now()
	c := loadWithInit(t, "tie.opt.tabWidth = 2\nwhile true do end")

	if elapsed := time.Since(started); elapsed > 3*time.Second {
		t.Fatalf("load took %v", elapsed)
	}

	assertNotApplied(t, c)
}

func TestInitLuaKeyNotation(t *testing.T) {
	cases := []struct{ written, bound string }{
		{"ctrl+l", "ctrl+l"},
		{"<C-l>", "ctrl+l"},
		{"<c-L>", "ctrl+l"},
		{"<M-x>", "alt+x"},
		{"<S-Tab>", "shift+tab"},
		{"<C-S-Left>", "ctrl+shift+left"},
		{"<M-C-x>", "alt+ctrl+x"},
		{"<CR>", "enter"},
		{"<Esc>", "esc"},
		{"<Tab>", "tab"},
		{"<BS>", "backspace"},
		{"<Space>", " "},
		{"<Up>", "up"},
		{"<Down>", "down"},
		{"<Left>", "left"},
		{"<Right>", "right"},
		{"<Home>", "home"},
		{"<End>", "end"},
		{"<PageUp>", "pgup"},
		{"<PageDown>", "pgdown"},
		{"<C-Home>", "ctrl+home"},
	}

	for _, tc := range cases {
		t.Run(tc.written, func(t *testing.T) {
			c := loadWithInit(t, `tie.keymap.set("editor", "`+tc.written+`", "lineEnd")`)

			if c.Init.Err != nil || c.Keymap.Editor[tc.bound] != "lineEnd" {
				t.Fatalf("%q bound %q, err %v", tc.bound, c.Keymap.Editor[tc.bound], c.Init.Err)
			}
		})
	}
}

func TestInitLuaUnsupportedKeyNotationNamesTheKey(t *testing.T) {
	for _, written := range []string{"<leader>w", "<Hyper-x>", "<F5>", "<C-l"} {
		t.Run(written, func(t *testing.T) {
			c := loadWithInit(t, "tie.opt.tabWidth = 2\ntie.keymap.set(\"editor\", \""+written+"\", \"lineEnd\")")

			assertNotApplied(t, c, written)
		})
	}
}

func TestMissingInitLuaLeavesNoError(t *testing.T) {
	c, err := Load(t.TempDir())

	if err != nil || c.Init.Err != nil {
		t.Fatalf("load err %v, init err %v", err, c.Init.Err)
	}
}

func BenchmarkInitLua200Lines(b *testing.B) {
	dir := b.TempDir()
	var script strings.Builder

	for range 100 {
		script.WriteString("tie.opt.tabWidth = 2\ntie.keymap.set(\"editor\", \"<C-l>\", \"lineEnd\")\n")
	}

	if err := os.WriteFile(filepath.Join(dir, initFile), []byte(script.String()), 0o644); err != nil {
		b.Fatal(err)
	}

	base := Builtin()

	for b.Loop() {
		c := *base
		c.Settings, c.Keymap = base.Settings, copyKeymap(base.Keymap)
		c.applyInitLua(dir)
	}
}

func TestInitLuaSyntaxErrorIsOneLine(t *testing.T) {
	c := loadWithInit(t, "tie.opt.wordWrap = = true\n")

	if c.Init.Err == nil || strings.Contains(c.Init.Err.Error(), "\n") {
		t.Fatalf("error %q is not one line", c.Init.Err)
	}
}

func TestSavingKeepsInitLuaValuesOutOfTheJSONFiles(t *testing.T) {
	dir := t.TempDir()
	writeConfigFile(t, dir, "settings.json", `{"tabWidth": 8}`)
	writeConfigFile(t, dir, initFile, "tie.opt.tabWidth = 2\ntie.keymap.set(\"editor\", \"ctrl+l\", \"lineEnd\")")
	c, err := Load(dir)

	if err != nil || c.Init.Err != nil {
		t.Fatalf("load err %v, init.lua err %v", err, c.Init.Err)
	}

	edited := c.Settings
	edited.WordWrap = true

	if err := SaveSettings(dir, c.Init.SettingsToSave(edited)); err != nil {
		t.Fatal(err)
	}

	if err := SaveKeymap(dir, c.Init.KeymapToSave(c.Keymap)); err != nil {
		t.Fatal(err)
	}

	os.Remove(filepath.Join(dir, initFile))
	saved, err := Load(dir)

	if err != nil {
		t.Fatal(err)
	}

	if saved.Settings.TabWidth != 8 || !saved.Settings.WordWrap || saved.Keymap.Editor["ctrl+l"] != "" {
		t.Fatalf("saved tabWidth %d, wordWrap %v, ctrl+l %q", saved.Settings.TabWidth, saved.Settings.WordWrap, saved.Keymap.Editor["ctrl+l"])
	}
}

func TestInitLuaBindsAnActionOnlyTheMenusOffer(t *testing.T) {
	c := loadWithInit(t, `tie.keymap.set("global", "<C-l>", "goToLine")`)

	if c.Init.Err != nil || c.Keymap.Global["ctrl+l"] != "goToLine" {
		t.Fatalf("ctrl+l %q, err %v", c.Keymap.Global["ctrl+l"], c.Init.Err)
	}
}

func TestFailedInitLuaLeavesListSettingsUntouched(t *testing.T) {
	c := loadWithInit(t, "tie.opt.statusBar = {left = {\"x\"}}\nerror(\"boom\")")

	if !slices.Equal(c.Settings.StatusBar.Left, Builtin().Settings.StatusBar.Left) {
		t.Fatalf("statusBar.left %v after a failed init.lua", c.Settings.StatusBar.Left)
	}
}

func TestSavingKeepsAnInitLuaListOutOfSettingsJSON(t *testing.T) {
	c := loadWithInit(t, `tie.opt.statusBar = {left = {"x"}}`)
	edited := c.Settings
	edited.WordWrap = true

	if saved := c.Init.SettingsToSave(edited); !slices.Equal(saved.StatusBar.Left, Builtin().Settings.StatusBar.Left) {
		t.Fatalf("saved statusBar.left %v", saved.StatusBar.Left)
	}
}

func TestACaughtSettingErrorAppliesNothingOfThatSetting(t *testing.T) {
	c := loadWithInit(t, `pcall(function() tie.opt.statusBar = {left = {"a"}, right = 5} end)`)

	if c.Init.Err != nil || !slices.Equal(c.Settings.StatusBar.Left, Builtin().Settings.StatusBar.Left) || c.Init.Settings["statusBar"] {
		t.Fatalf("err %v, statusBar.left %v, locked %v", c.Init.Err, c.Settings.StatusBar.Left, c.Init.Settings["statusBar"])
	}
}

func TestInitLuaRejectsKeysTieCannotReceive(t *testing.T) {
	for _, written := range []string{"foo", "ctrl+", "", "hyper+x", "<C-S-s>", "ctrl+shift+s"} {
		t.Run(written, func(t *testing.T) {
			c := loadWithInit(t, "tie.opt.tabWidth = 2\ntie.keymap.set(\"editor\", \""+written+"\", \"lineEnd\")")

			assertNotApplied(t, c, "unsupported key")
		})
	}
}

func TestInitLuaShiftLetterBindsTheUppercaseLetter(t *testing.T) {
	for _, written := range []string{"<S-a>", "shift+a"} {
		t.Run(written, func(t *testing.T) {
			c := loadWithInit(t, `tie.keymap.set("tree", "`+written+`", "newFolder")`)

			if c.Init.Err != nil || c.Keymap.Tree["A"] != "newFolder" {
				t.Fatalf("A bound %q, err %v", c.Keymap.Tree["A"], c.Init.Err)
			}
		})
	}
}

func TestInitLuaRequireIgnoresPackagePath(t *testing.T) {
	outside := t.TempDir()
	writeConfigFile(t, outside, "escape.lua", `tie.opt.tabWidth = 7`)
	c := loadWithInit(t, "package.path = \""+filepath.Join(outside, "?.lua")+"\"\nrequire(\"escape\")")

	if c.Settings.TabWidth == 7 || c.Init.Err == nil {
		t.Fatalf("require loaded a file outside the lua folder: tabWidth %d, err %v", c.Settings.TabWidth, c.Init.Err)
	}
}

func TestInitLuaCannotPrint(t *testing.T) {
	c := loadWithInit(t, "assert(print == nil and _printregs == nil, \"present\")\ntie.opt.tabWidth = 2")

	if c.Init.Err != nil || c.Settings.TabWidth != 2 {
		t.Fatalf("print reachable: %v", c.Init.Err)
	}
}

func TestMissingModuleErrorIsOneLine(t *testing.T) {
	c := loadWithInit(t, `require("nope")`)

	assertNotApplied(t, c, "nope")

	if strings.ContainsAny(c.Init.Err.Error(), "\n\t") {
		t.Fatalf("error %q is not one line", c.Init.Err)
	}
}

func TestSettingTypeErrorsSayWhatWasWanted(t *testing.T) {
	cases := []struct{ script, want string }{
		{`tie.opt.tabWidth = "wide"`, "tie.opt.tabWidth: want number, got string"},
		{`tie.opt.statusBar = {left = {1}}`, "tie.opt.statusBar.left: want string, got number"},
		{`tie.opt.statusBar = {left = 3}`, "tie.opt.statusBar.left: want list of string, got number"},
		{`tie.opt.wordWrap = nil`, "tie.opt.wordWrap"},
	}

	for _, tc := range cases {
		t.Run(tc.want, func(t *testing.T) {
			c := loadWithInit(t, tc.script)

			assertNotApplied(t, c, tc.want)
		})
	}
}

func TestInitLuaReadsTheCurrentSettingValue(t *testing.T) {
	c := loadWithInit(t, "tie.opt.tabWidth = (tie.opt.tabWidth or 0) + 1\ntie.opt.wordWrap = not tie.opt.wordWrap")

	if c.Init.Err != nil || c.Settings.TabWidth != Builtin().Settings.TabWidth+1 || c.Settings.WordWrap == Builtin().Settings.WordWrap {
		t.Fatalf("tabWidth %d, wordWrap %v, err %v", c.Settings.TabWidth, c.Settings.WordWrap, c.Init.Err)
	}
}

func TestAssigningInsideASettingTableSaysHowToSetIt(t *testing.T) {
	c := loadWithInit(t, `tie.opt.statusBar.left = {"a"}`)

	assertNotApplied(t, c, "set tie.opt.statusBar = {left = …}")
}

func TestListSettingsKeepNoOldItems(t *testing.T) {
	cases := []struct{ name, script string }{
		{"nil item", `tie.opt.statusBar = {left = {"a", nil, "c"}}`},
		{"empty table item", `tie.opt.statusBar = {left = {"a", {}}}`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := loadWithInit(t, tc.script)

			if c.Init.Err == nil && slices.Contains(c.Settings.StatusBar.Left, Builtin().Settings.StatusBar.Left[1]) {
				t.Fatalf("old item leaked: %v", c.Settings.StatusBar.Left)
			}
		})
	}
}

func TestAnEmptyTableForAPlainSettingIsAnError(t *testing.T) {
	c := loadWithInit(t, `tie.opt.tabWidth = {}`)

	assertNotApplied(t, c, "tie.opt.tabWidth")
}

func TestHugeNumbersSayOutOfRange(t *testing.T) {
	for _, script := range []string{`tie.opt.maxFileBytes = 1e30`, `tie.opt.maxFileBytes = math.huge`} {
		t.Run(script, func(t *testing.T) {
			c := loadWithInit(t, script)

			assertNotApplied(t, c, "tie.opt.maxFileBytes: number out of range")
		})
	}
}

func TestCtrlSpaceBindsWhatTheTerminalSends(t *testing.T) {
	c := loadWithInit(t, `tie.keymap.set("editor", "<C-Space>", "lineEnd")`)

	if c.Init.Err != nil || c.Keymap.Editor["ctrl+@"] != "lineEnd" {
		t.Fatalf("ctrl+@ %q, err %v", c.Keymap.Editor["ctrl+@"], c.Init.Err)
	}
}

func TestInitLuaRefusesKeysTheTerminalNeverSends(t *testing.T) {
	for _, written := range []string{"<S-CR>", "<S-1>", "shift+enter", "ctrl+ctrl+s", "<C-C-s>", "click"} {
		t.Run(written, func(t *testing.T) {
			c := loadWithInit(t, "tie.opt.tabWidth = 2\ntie.keymap.set(\"editor\", \""+written+"\", \"lineEnd\")")

			assertNotApplied(t, c, "unsupported key")
		})
	}
}

func TestInitLuaBindsEveryClickModifier(t *testing.T) {
	for _, written := range []string{"ctrl+click", "alt+click", "shift+click"} {
		t.Run(written, func(t *testing.T) {
			c := loadWithInit(t, `tie.keymap.set("editor", "`+written+`", "goToDefinition")`)

			if c.Init.Err != nil || c.Keymap.Editor[written] != "goToDefinition" {
				t.Fatalf("%s bound %q, err %v", written, c.Keymap.Editor[written], c.Init.Err)
			}
		})
	}
}

const readOnlyListError = "tie.opt.statusBar.left is read-only; set lists whole: tie.opt.statusBar = {left = {…}}"

func TestEditingAListSettingInPlaceIsAnError(t *testing.T) {
	for _, edit := range []string{
		`tie.opt.statusBar.left[1] = "x"`,
		`table.insert(tie.opt.statusBar.left, "x")`,
		`table.insert(tie.opt.statusBar.left, 1, "x")`,
		`table.remove(tie.opt.statusBar.left)`,
	} {
		t.Run(edit, func(t *testing.T) {
			c := loadWithInit(t, "tie.opt.tabWidth = 2\n"+edit)

			assertNotApplied(t, c, readOnlyListError)
		})
	}
}

func TestAListSettingCanBeRead(t *testing.T) {
	c := loadWithInit(t, strings.Join([]string{
		`local left = tie.opt.statusBar.left`,
		`local copied = {}`,
		`for i, item in ipairs(left) do copied[i] = item end`,
		`assert(#left == #copied and left[1] == copied[1], "list not readable")`,
		`table.insert(copied, "x")`,
		`tie.opt.statusBar = {left = copied}`,
	}, "\n"))

	want := append(slices.Clone(Builtin().Settings.StatusBar.Left), "x")

	if c.Init.Err != nil || !slices.Equal(c.Settings.StatusBar.Left, want) {
		t.Fatalf("statusBar.left %v, err %v", c.Settings.StatusBar.Left, c.Init.Err)
	}
}
