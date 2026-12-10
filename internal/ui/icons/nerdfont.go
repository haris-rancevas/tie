package icons

import (
	"encoding/base64"
	"regexp"
	"strings"
)

var (
	nerdFontName = regexp.MustCompile(`NerdFont|NF[MP]?\b`)
	plistData    = regexp.MustCompile(`(?s)<data>(.*?)</data>`)
)

const (
	iTermProgram         = "iTerm.app"
	appleTerminalProgram = "Apple_Terminal"
)

var (
	defaultMacTerms      = map[string]bool{"xterm-256color": true, "xterm": true}
	otherTerminalMarkers = []string{"ALACRITTY_WINDOW_ID", "KITTY_WINDOW_ID", "WEZTERM_PANE", "TERMINAL_EMULATOR", "GHOSTTY_RESOURCES_DIR", "VSCODE_INJECTION"}
)

func HasNerdFont(getenv func(string) string, profileFonts func(program string) (string, bool)) bool {
	program := getenv("TERM_PROGRAM")

	if !runsIn(program, getenv) {
		return true
	}

	fonts, read := profileFonts(program)

	return !read || fonts == "" || usesNerdFont(fonts)
}

func runsIn(program string, getenv func(string) string) bool {
	if !defaultMacTerms[getenv("TERM")] || runsInOtherTerminal(getenv) {
		return false
	}

	switch program {
	case iTermProgram:
		return getenv("ITERM_SESSION_ID") != "" || getenv("LC_TERMINAL") == "iTerm2"
	case appleTerminalProgram:
		return getenv("TERM_SESSION_ID") != ""
	}

	return false
}

func runsInOtherTerminal(getenv func(string) string) bool {
	for _, marker := range otherTerminalMarkers {
		if getenv(marker) != "" {
			return true
		}
	}

	return false
}

// shortcut: true when any profile uses a Nerd Font, not just the one running tie; read the active profile if people mix fonts.
func usesNerdFont(profiles string) bool { return nerdFontName.MatchString(profiles) }

func ArchivedText(plistXML string) string {
	var text strings.Builder

	for _, blob := range plistData.FindAllStringSubmatch(plistXML, -1) {
		decoded, _ := base64.StdEncoding.DecodeString(strings.Join(strings.Fields(blob[1]), ""))
		text.Write(decoded)
	}

	return text.String()
}
