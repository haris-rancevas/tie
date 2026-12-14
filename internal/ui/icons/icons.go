package icons

import (
	"path/filepath"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"tie/config"
	"tie/internal/ui/theme"
)

type Icon struct {
	Glyph string
	Color lipgloss.Color
}

var table config.Icons

func For(path string, isDir, open bool) Icon {
	return fromConfig(lookup(path, isDir, open))
}

func lookup(path string, isDir, open bool) config.Icon {
	switch {
	case isDir && open:
		return table.FolderOpen
	case isDir:
		return table.Folder
	}

	if len(table.ByName) == 0 && len(table.ByExtension) == 0 {
		return table.File
	}
	name := strings.ToLower(filepath.Base(path))
	if icon, ok := table.ByName[name]; ok {
		return icon
	}

	if icon, ok := table.ByExtension[filepath.Ext(name)]; ok {
		return icon
	}

	return table.File
}

func UI() config.UIIcons { return resolvedUI }

func Label(glyph, text string) string { return strings.TrimSpace(glyph + " " + text) }

const (
	glyphWidth   = 1
	leadingGap   = 2
	leadingWidth = glyphWidth + leadingGap
)

func SectionLabel(glyph, title string) string {
	return Leading(glyph, lipgloss.NoColor{}) + lipgloss.NewStyle().Foreground(theme.Muted).Render(title)
}

func Leading(glyph string, bg lipgloss.TerminalColor) string {
	if glyph == "" {
		return ""
	}
	return lipgloss.NewStyle().Foreground(theme.Muted).Background(bg).Width(leadingWidth).Render(resolve(glyph, theme.Fg))
}

func fromConfig(i config.Icon) Icon {
	return Icon{resolve(i.Glyph, lipgloss.Color(i.Color)), lipgloss.Color(i.Color)}
}

func (i Icon) Prefix(bg lipgloss.TerminalColor) string {
	if i.Glyph == "" {
		return ""
	}
	return lipgloss.NewStyle().Foreground(i.Color).Background(bg).Render(i.Glyph + " ")
}

func BackButton(style lipgloss.Style) string { return navigationButton(table.UI.Back, style) }

func PaletteButton(style lipgloss.Style) string { return navigationButton(table.UI.Palette, style) }

func navigationButton(spec string, style lipgloss.Style) string {
	// Kitty encodes the image ID in the foreground. Tint the SVG itself.
	color, _ := style.GetForeground().(lipgloss.Color)
	glyph := resolveWidth(spec, color, 2)
	if lipgloss.Width(glyph) == 1 {
		glyph = " " + glyph + " "
	}
	return style.Render(glyph)
}
