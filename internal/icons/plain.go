package icons

import (
	"path/filepath"
	"strings"
)

var (
	bundlesNerdFont   = map[string]bool{"ghostty": true, "wezterm": true, "kitty": true}
	borrowsNerdFont   = map[string]bool{"iterm.app": true}
	nerdFontFileMatch = "*NerdFont*"
)

// HasNerdFont reports whether the terminal can draw Nerd Font symbols: some
// ship them, iTerm2 borrows them from any installed Nerd Font, and the rest
// (Terminal.app among them) only draw them from their own profile font,
// which tie cannot see.
func HasNerdFont(getenv func(string) string, installed bool) bool {
	program, term := strings.ToLower(getenv("TERM_PROGRAM")), getenv("TERM")
	return bundlesNerdFont[program] || getenv("KITTY_WINDOW_ID") != "" ||
		strings.Contains(term, "ghostty") || strings.Contains(term, "kitty") ||
		borrowsNerdFont[program] && installed
}

func NerdFontInstalled(fontDirs ...string) bool {
	for _, dir := range fontDirs {
		if found, _ := filepath.Glob(filepath.Join(dir, nerdFontFileMatch)); len(found) > 0 {
			return true
		}
	}
	return false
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
