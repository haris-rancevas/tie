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

type Terminal string

const (
	ITerm2        Terminal = "iTerm2"
	AppleTerminal Terminal = "Terminal.app"
	ShipsIcons    Terminal = "ships icons"
	Unknown       Terminal = ""
)

var (
	defaultMacTerms      = map[string]bool{"xterm-256color": true, "xterm": true}
	otherTerminalMarkers = []string{"ALACRITTY_WINDOW_ID", "KITTY_WINDOW_ID", "WEZTERM_PANE", "TERMINAL_EMULATOR", "GHOSTTY_RESOURCES_DIR", "VSCODE_INJECTION"}
	iconTerminalMarkers  = map[string]string{"ghostty": "GHOSTTY_RESOURCES_DIR", "kitty": "KITTY_WINDOW_ID", "wezterm": "WEZTERM_PANE"}
)

func HasNerdFont(getenv func(string) string, profileFonts func(program string) (string, bool)) bool {
	terminal := TerminalIn(getenv)

	if terminal != ITerm2 && terminal != AppleTerminal {
		return true
	}

	fonts, read := profileFonts(getenv("TERM_PROGRAM"))

	return !read || fonts == "" || usesNerdFont(fonts)
}

func TerminalIn(getenv func(string) string) Terminal {
	if mac := macTerminal(getenv); mac != Unknown {
		return mac
	}

	for name, own := range iconTerminalMarkers {
		if shipsIconsAs(name, own, getenv) {
			return ShipsIcons
		}
	}

	return Unknown
}

func shipsIconsAs(name, own string, getenv func(string) string) bool {
	program := strings.ToLower(getenv("TERM_PROGRAM"))
	claimed := program == name || program == "" && getenv(own) != ""

	return claimed && !anySet(foreignMarkers(own), getenv)
}

func foreignMarkers(own string) []string {
	var foreign []string

	for _, marker := range otherTerminalMarkers {
		if marker != own {
			foreign = append(foreign, marker)
		}
	}

	return foreign
}

func macTerminal(getenv func(string) string) Terminal {
	if !defaultMacTerms[getenv("TERM")] || anySet(otherTerminalMarkers, getenv) {
		return Unknown
	}

	switch getenv("TERM_PROGRAM") {
	case iTermProgram:
		if getenv("ITERM_SESSION_ID") != "" || getenv("LC_TERMINAL") == "iTerm2" {
			return ITerm2
		}
	case appleTerminalProgram:
		if getenv("TERM_SESSION_ID") != "" {
			return AppleTerminal
		}
	}

	return Unknown
}

func anySet(markers []string, getenv func(string) string) bool {
	for _, marker := range markers {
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
