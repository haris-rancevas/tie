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

func TestOnlyTerminalsThatShipNerdFontSymbolsKeepTheIcons(t *testing.T) {
	cases := map[string]bool{"ghostty": true, "WezTerm": true, "Apple_Terminal": false, "iTerm.app": false, "vscode": false}
	for program, want := range cases {
		if got := HasNerdFont(env(map[string]string{"TERM_PROGRAM": program})); got != want {
			t.Errorf("%s: got %v", program, got)
		}
	}
	if !HasNerdFont(env(map[string]string{"TERM": "xterm-kitty"})) || !HasNerdFont(env(map[string]string{"TERM": "xterm-ghostty"})) {
		t.Error("kitty and ghostty are also known by TERM")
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
