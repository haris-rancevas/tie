package media

import (
	"bytes"
	"embed"
	"fmt"
	"os"
	"strings"

	"github.com/srwiley/oksvg"

	"tie/config"
	"tie/internal/ui/icons"
	"tie/internal/ui/media/internal/decode"
	"tie/internal/ui/media/internal/graphics"
)

//go:embed assets/*.svg assets/*-LICENSE
var iconFiles embed.FS

// InitIcons runs after Bubble Tea enters the alternate screen.
func InitIcons(cfg config.Icons) {
	k, ok := DefaultRenderer().(*graphics.Kitty)
	if !ok || !imageIcons(os.Getenv) {
		return
	}

	icons.ConfigureWith(cfg, iconDrawer(k))
}

// Unicode placements require more than support for inline images.
func imageIcons(getenv func(string) string) bool {
	mode := getenv("TIE_ICONS")
	if mode == "text" || mode == "ascii" || strings.HasPrefix(getenv("TERM"), "tmux") {
		return false
	}

	switch strings.ToLower(getenv("TERM_PROGRAM")) {
	case "ghostty", "kitty":
		return true
	case "iterm.app":
		var major, minor int
		fmt.Sscanf(getenv("TERM_PROGRAM_VERSION"), "%d.%d", &major, &minor)

		return major > 3 || major == 3 && minor >= 6
	}

	term := getenv("TERM")
	return strings.Contains(term, "ghostty") || strings.Contains(term, "kitty") || getenv("KITTY_WINDOW_ID") != ""
}

func iconDrawer(k *graphics.Kitty) icons.Draw {
	type key struct {
		name, color string
		cols        int
	}
	cells := make(map[key]string)

	return func(name, color string, cols int) string {
		id := key{name, color, cols}

		if cell, ok := cells[id]; ok {
			return cell
		}

		if len(cells) >= 256 || strings.Contains(name, "/") {
			return ""
		}

		svg, err := iconFiles.ReadFile("assets/" + name + ".svg")
		if err != nil {
			return ""
		}

		if color == "" {
			color = "#aaaaaa"
		}
		svg = bytes.ReplaceAll(svg, []byte("currentColor"), []byte(color))
		icon, err := oksvg.ReadIconStream(bytes.NewReader(svg))
		if err != nil {
			return ""
		}

		// SetTarget scales the paths but oksvg keeps stroke widths in pixels.
		const side = 48
		for i := range icon.SVGPaths {
			icon.SVGPaths[i].LineWidth *= side / icon.ViewBox.W
		}

		img := decode.Rasterize(icon, side)
		cell := k.Lines(img, cols, 1, graphics.IconBase+uint32(len(cells)))[0]
		cells[id] = cell

		return cell
	}
}
