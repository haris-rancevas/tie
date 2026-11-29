// Package icons maps file names to Nerd Font glyphs and colors.
// Requires a Nerd Font in the terminal (https://www.nerdfonts.com).
package icons

import (
	"path/filepath"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

type Icon struct {
	Glyph string
	Color lipgloss.Color
}

var (
	folder     = Icon{"", "#dcb67a"}
	folderOpen = Icon{"", "#dcb67a"}
	file       = Icon{"", "#8a8f98"}

	byName = map[string]Icon{
		"go.mod":     {"", "#00add8"},
		"go.sum":     {"", "#00add8"},
		"makefile":   {"", "#6d8086"},
		"dockerfile": {"", "#2496ed"},
		".gitignore": {"", "#f14e32"},
		"license":    {"", "#cbcb41"},
	}

	byExt = map[string]Icon{
		".go":   {"", "#00add8"},
		".js":   {"", "#f1e05a"},
		".mjs":  {"", "#f1e05a"},
		".jsx":  {"", "#61dafb"},
		".ts":   {"", "#3178c6"},
		".tsx":  {"", "#3178c6"},
		".py":   {"", "#ffd43b"},
		".rs":   {"", "#dea584"},
		".c":    {"", "#599eff"},
		".h":    {"", "#a074c4"},
		".cpp":  {"", "#f34b7d"},
		".java": {"", "#cc3e44"},
		".rb":   {"", "#cc342d"},
		".php":  {"", "#a074c4"},
		".lua":  {"", "#51a0cf"},
		".sh":   {"", "#89e051"},
		".zsh":  {"", "#89e051"},
		".html": {"", "#e44d26"},
		".css":  {"", "#42a5f5"},
		".scss": {"", "#f55385"},
		".json": {"", "#cbcb41"},
		".yaml": {"", "#cb171e"},
		".yml":  {"", "#cb171e"},
		".toml": {"", "#9c4221"},
		".md":   {"", "#519aba"},
		".txt":  {"", "#8a8f98"},
		".sql":  {"", "#dad8d8"},
		".lock": {"", "#8a8f98"},
		".png":  {"", "#a074c4"},
		".jpg":  {"", "#a074c4"},
		".svg":  {"", "#ffb13b"},
	}
)

func For(path string, isDir, open bool) Icon {
	if isDir {
		if open {
			return folderOpen
		}
		return folder
	}
	name := strings.ToLower(filepath.Base(path))
	if ic, ok := byName[name]; ok {
		return ic
	}
	if ic, ok := byExt[filepath.Ext(name)]; ok {
		return ic
	}
	return file
}

// Render returns the colored glyph; bg keeps the background when drawn inside a styled row.
func (i Icon) Render(bg lipgloss.TerminalColor) string {
	return lipgloss.NewStyle().Foreground(i.Color).Background(bg).Render(i.Glyph)
}
