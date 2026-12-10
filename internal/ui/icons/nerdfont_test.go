package icons

import (
	"encoding/base64"
	"strings"
	"testing"
)

const (
	iTerm          = "iTerm.app"
	appleTerminal  = "Apple_Terminal"
	nerdProfile    = `"Normal Font" = "JetBrainsMonoNFM-Regular 13";`
	nonASCIINerd   = `"Normal Font" = "Monaco 12"; "Non Ascii Font" = "SymbolsNFM 12";`
	monacoProfile  = `"Normal Font" = "Monaco 12";`
	appleNerd      = "bplist JetBrainsMonoNerdFontMono-Regular NSFont"
	sfMonoProfile  = "bplist SFMono-Regular NSFont"
	symbolsProfile = `"Non Ascii Font" = "SymbolsNerdFontMono-Regular 12";`
)

var (
	realITerm         = map[string]string{"TERM_PROGRAM": iTerm, "ITERM_SESSION_ID": "w0t0p0:1", "TERM": "xterm-256color"}
	realAppleTerminal = map[string]string{"TERM_PROGRAM": appleTerminal, "TERM_SESSION_ID": "1A2B", "TERM": "xterm-256color"}
)

func with(vars map[string]string, name, value string) map[string]string {
	merged := map[string]string{name: value}

	for k, v := range vars {
		if k != name {
			merged[k] = v
		}
	}

	return merged
}

func env(vars map[string]string) func(string) string {
	return func(k string) string { return vars[k] }
}

func prefs(fonts string) func(string) (string, bool) {
	return func(string) (string, bool) { return fonts, true }
}

func unreadablePrefs(string) (string, bool) { return "", false }

func TestTieStartsUnlessAMacTerminalSurelyLacksANerdFont(t *testing.T) {
	cases := []struct {
		name  string
		vars  map[string]string
		fonts func(string) (string, bool)
		want  bool
	}{
		{"iTerm2 Nerd profile", realITerm, prefs(nerdProfile), true},
		{"iTerm2 Nerd non-ASCII font", realITerm, prefs(nonASCIINerd), true},
		{"iTerm2 Symbols Nerd Font Mono", realITerm, prefs(symbolsProfile), true},
		{"iTerm2 Monaco", realITerm, prefs(monacoProfile), false},
		{"iTerm2 known by LC_TERMINAL, Monaco", map[string]string{"TERM_PROGRAM": iTerm, "LC_TERMINAL": "iTerm2", "TERM": "xterm"}, prefs(monacoProfile), false},
		{"iTerm2 unreadable prefs", realITerm, unreadablePrefs, true},
		{"iTerm2 empty prefs", realITerm, prefs(""), true},
		{"Terminal.app Nerd", realAppleTerminal, prefs(appleNerd), true},
		{"Terminal.app SF Mono", realAppleTerminal, prefs(sfMonoProfile), false},
		{"Terminal.app unreadable prefs", realAppleTerminal, unreadablePrefs, true},
		{"TERM_PROGRAM iTerm.app inherited by another terminal", map[string]string{"TERM_PROGRAM": iTerm}, prefs(monacoProfile), true},
		{"TERM_PROGRAM Apple_Terminal inherited by another terminal", map[string]string{"TERM_PROGRAM": appleTerminal}, prefs(sfMonoProfile), true},
		{"Terminal.app markers inherited by Alacritty's TERM", with(realAppleTerminal, "TERM", "alacritty"), prefs(sfMonoProfile), true},
		{"Terminal.app markers inherited by Alacritty", with(realAppleTerminal, "ALACRITTY_WINDOW_ID", "1"), prefs(sfMonoProfile), true},
		{"iTerm2 markers inherited by kitty", with(realITerm, "KITTY_WINDOW_ID", "1"), prefs(monacoProfile), true},
		{"iTerm2 markers inherited by WezTerm", with(realITerm, "WEZTERM_PANE", "0"), prefs(monacoProfile), true},
		{"iTerm2 markers inherited by a JetBrains terminal", with(realITerm, "TERMINAL_EMULATOR", "JetBrains-JediTerm"), prefs(monacoProfile), true},
		{"Terminal.app markers inherited by Ghostty", with(realAppleTerminal, "GHOSTTY_RESOURCES_DIR", "/Applications/Ghostty.app"), prefs(sfMonoProfile), true},
		{"Terminal.app markers inherited by VS Code", with(realAppleTerminal, "VSCODE_INJECTION", "1"), prefs(sfMonoProfile), true},
		{"Ghostty", map[string]string{"TERM_PROGRAM": "ghostty"}, prefs(monacoProfile), true},
		{"cmux", map[string]string{"TERM": "xterm-ghostty"}, prefs(monacoProfile), true},
		{"kitty", map[string]string{"TERM": "xterm-kitty"}, prefs(monacoProfile), true},
		{"WezTerm", map[string]string{"TERM_PROGRAM": "WezTerm"}, prefs(monacoProfile), true},
		{"vscode", map[string]string{"TERM_PROGRAM": "vscode"}, prefs(monacoProfile), true},
		{"tmux", map[string]string{"TERM_PROGRAM": "tmux", "TMUX": "/tmp/tmux"}, prefs(monacoProfile), true},
		{"unknown terminal", map[string]string{"TERM_PROGRAM": "Hyper"}, prefs(monacoProfile), true},
		{"empty env", map[string]string{}, prefs(monacoProfile), true},
	}

	for _, c := range cases {
		got := HasNerdFont(env(c.vars), c.fonts)

		if got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestTerminalFontNamesAreReadFromItsArchivedProfiles(t *testing.T) {
	archived := base64.StdEncoding.EncodeToString([]byte("bplist\x00\x01JetBrainsMonoNF-Regular\x02classesVNSFont"))
	plist := "<plist><dict><key>Font</key><data>\n\t" + archived[:10] + "\n\t" + archived[10:] + "\n</data></dict></plist>"

	if got := ArchivedText(plist); !strings.Contains(got, "JetBrainsMonoNF-Regular") {
		t.Fatalf("got %q", got)
	}
}

func TestTerminalInNamesTheTerminalTieRunsIn(t *testing.T) {
	cases := []struct {
		name string
		vars map[string]string
		want Terminal
	}{
		{"iTerm2 by ITERM_SESSION_ID", realITerm, ITerm2},
		{"iTerm2 by LC_TERMINAL", map[string]string{"TERM_PROGRAM": iTerm, "LC_TERMINAL": "iTerm2", "TERM": "xterm"}, ITerm2},
		{"Terminal.app", realAppleTerminal, AppleTerminal},
		{"TERM_PROGRAM iTerm.app inherited without markers", map[string]string{"TERM_PROGRAM": iTerm, "TERM": "xterm-256color"}, Unknown},
		{"TERM_PROGRAM Apple_Terminal inherited without markers", map[string]string{"TERM_PROGRAM": appleTerminal, "TERM": "xterm-256color"}, Unknown},
		{"Ghostty", map[string]string{"TERM_PROGRAM": "ghostty"}, ShipsIcons},
		{"Ghostty by its resources dir", map[string]string{"GHOSTTY_RESOURCES_DIR": "/Applications/Ghostty.app"}, ShipsIcons},
		{"kitty", map[string]string{"KITTY_WINDOW_ID": "1"}, ShipsIcons},
		{"WezTerm", map[string]string{"TERM_PROGRAM": "WezTerm"}, ShipsIcons},
		{"Terminal.app markers inherited by kitty", with(realAppleTerminal, "KITTY_WINDOW_ID", "1"), Unknown},
		{"Ghostty env inherited by Alacritty", map[string]string{"TERM_PROGRAM": "ghostty", "GHOSTTY_RESOURCES_DIR": "/x", "ALACRITTY_WINDOW_ID": "1", "TERM": "alacritty"}, Unknown},
		{"Ghostty env inherited by VS Code", map[string]string{"TERM_PROGRAM": "vscode", "GHOSTTY_RESOURCES_DIR": "/x", "VSCODE_INJECTION": "1"}, Unknown},
		{"kitty env inherited by a JetBrains terminal", map[string]string{"KITTY_WINDOW_ID": "1", "TERMINAL_EMULATOR": "JetBrains-JediTerm"}, Unknown},
		{"WezTerm with its pane", map[string]string{"TERM_PROGRAM": "WezTerm", "WEZTERM_PANE": "0"}, ShipsIcons},
		{"vscode", map[string]string{"TERM_PROGRAM": "vscode"}, Unknown},
		{"empty env", map[string]string{}, Unknown},
	}

	for _, c := range cases {
		got := TerminalIn(env(c.vars))

		if got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}
