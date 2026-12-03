package icons

import "strings"

var nerdFontTerminals = map[string]bool{"ghostty": true, "wezterm": true, "kitty": true}

// HasNerdFont reports whether the terminal ships the Nerd Font symbols itself.
// Others draw them only if the user set such a font, which tie cannot see.
func HasNerdFont(getenv func(string) string) bool {
	term := getenv("TERM")
	return nerdFontTerminals[strings.ToLower(getenv("TERM_PROGRAM"))] || getenv("KITTY_WINDOW_ID") != "" ||
		strings.Contains(term, "ghostty") || strings.Contains(term, "kitty")
}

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
