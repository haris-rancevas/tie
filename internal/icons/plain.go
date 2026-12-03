package icons

import (
	"regexp"
	"strings"
)

var (
	bundlesNerdFont = map[string]bool{"ghostty": true, "wezterm": true, "kitty": true}
	// Nerd Font PostScript names end in NerdFont, NerdFontMono, NF, NFM or NFP.
	nerdFontName = regexp.MustCompile(`NerdFont|NF[MP]?-`)
)

// HasNerdFont reports whether the terminal can draw Nerd Font symbols: some
// ship them, iTerm2 draws them only from its profile font, and the rest
// (Terminal.app among them) only from a font tie cannot see.
func HasNerdFont(getenv func(string) string, iTermProfiles func() string) bool {
	program, term := strings.ToLower(getenv("TERM_PROGRAM")), getenv("TERM")
	if program == "iterm.app" {
		return ITermUsesNerdFont(iTermProfiles())
	}
	return bundlesNerdFont[program] || getenv("KITTY_WINDOW_ID") != "" ||
		strings.Contains(term, "ghostty") || strings.Contains(term, "kitty")
}

// shortcut: true when any profile uses a Nerd Font, not just the one running tie; read ITERM_PROFILE's entry if people mix fonts.
func ITermUsesNerdFont(profiles string) bool { return nerdFontName.MatchString(profiles) }

const unknownGlyph = '•'

// PlainGlyphs swaps every Nerd Font glyph in a screen for its one-cell stand-in.
func PlainGlyphs(table map[string]string) func(string) string {
	stand := map[rune]rune{}
	for nerd, plain := range table {
		stand[[]rune(nerd)[0]] = []rune(plain)[0]
	}
	return func(screen string) string {
		return strings.Map(func(r rune) rune {
			if !isNerd(r) {
				return r
			}
			if p, ok := stand[r]; ok {
				return p
			}
			return unknownGlyph
		}, screen)
	}
}

// Nerd Fonts live in the BMP private use area and plane 15; plane 16 is kept
// for image placeholders.
func isNerd(r rune) bool { return r >= 0xe000 && r <= 0xf8ff || r >= 0xf0000 && r <= 0xfffff }
