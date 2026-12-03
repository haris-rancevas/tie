package icons

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/mattn/go-runewidth"

	"tie/config"
)

func env(vars map[string]string) func(string) string {
	return func(k string) string { return vars[k] }
}

func TestOnlyTerminalsThatCanDrawNerdFontSymbolsKeepTheIcons(t *testing.T) {
	nerdProfile := func() string { return `"Normal Font" = "JetBrainsMonoNFM-Regular 13";` }
	monacoProfile := func() string { return `"Normal Font" = "Monaco 12";` }
	cases := []struct {
		program  string
		profiles func() string
		want     bool
	}{
		{"ghostty", monacoProfile, true},
		{"WezTerm", monacoProfile, true},
		{"iTerm.app", nerdProfile, true},
		{"iTerm.app", monacoProfile, false},
		{"Apple_Terminal", nerdProfile, false},
		{"vscode", nerdProfile, false},
	}
	for _, c := range cases {
		if got := HasNerdFont(env(map[string]string{"TERM_PROGRAM": c.program}), c.profiles); got != c.want {
			t.Errorf("%s with %q: got %v", c.program, c.profiles(), got)
		}
	}
	if !HasNerdFont(env(map[string]string{"TERM": "xterm-kitty"}), monacoProfile) || !HasNerdFont(env(map[string]string{"TERM": "xterm-ghostty"}), monacoProfile) {
		t.Error("kitty and ghostty are also known by TERM")
	}
}

func TestITermDrawsNerdIconsOnlyWhenAProfileFontIsANerdFont(t *testing.T) {
	monaco := `( { "Normal Font" = "Monaco 12"; "Non Ascii Font" = "Monaco 12"; } )`
	nerd := `( { "Normal Font" = "JetBrainsMonoNFM-Regular 13"; }, { "Non Ascii Font" = "SymbolsNerdFontMono-Regular 12"; } )`
	if ITermUsesNerdFont(monaco) {
		t.Error("Monaco has no Nerd icons")
	}
	if !ITermUsesNerdFont(nerd) {
		t.Error("a Nerd Font profile draws them")
	}
}

func TestPlainGlyphsStandInForNerdOnesAndLeaveTheRestAlone(t *testing.T) {
	plain := PlainGlyphs(map[string]string{"\ue627": "●"})
	if got := plain("go \ue627 ? \uf8f0 \U000f0295 ok \U0010eeee"); got != "go ● ? • • ok \U0010eeee" {
		t.Fatalf("got %q", got)
	}
}

func nerdGlyphs(v any, found map[rune]bool) {
	switch v := v.(type) {
	case map[string]any:
		for _, x := range v {
			nerdGlyphs(x, found)
		}
	case []any:
		for _, x := range v {
			nerdGlyphs(x, found)
		}
	case string:
		for _, r := range v {
			if isNerd(r) {
				found[r] = true
			}
		}
	}
}

func TestEveryNerdGlyphInTheDefaultsHasAOneCellStandIn(t *testing.T) {
	found := map[rune]bool{}
	for _, file := range []string{"icons.json", "settings_schema.json"} {
		data, _ := os.ReadFile("../../config/" + file)
		var parsed any
		if err := json.Unmarshal(data, &parsed); err != nil {
			t.Fatal(err)
		}
		nerdGlyphs(parsed, found)
	}
	table := config.Default().PlainGlyphs
	for r := range found {
		stand, ok := table[string(r)]
		if !ok || runewidth.StringWidth(stand) != 1 || strings.ContainsFunc(stand, isNerd) {
			t.Errorf("U+%04X has no one-cell plain stand-in (got %q)", r, stand)
		}
	}
}
