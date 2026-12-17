package media

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	"os"
	"strings"

	"golang.org/x/sys/unix"

	"tie/config"
	"tie/internal/ui/icons"
	"tie/internal/ui/media/internal/decode"
	"tie/internal/ui/media/internal/graphics"
)

const (
	defaultCellWidth, defaultCellHeight = 1, 2
	// textMiddle is how far down a cell the middle of a capital letter sits.
	textMiddle = 0.55
)

//go:embed assets/*.svg assets/*-LICENSE assets/*-NOTICE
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

	return strings.Contains(term, "ghostty") || strings.Contains(term, "kitty") || getenv("KITTY_WINDOW_ID") != "" || inRex(getenv)
}

// cellPixels is zero when the terminal does not report its size in pixels.
func cellPixels(fd uintptr) image.Point {
	size, err := unix.IoctlGetWinsize(int(fd), unix.TIOCGWINSZ)
	if err != nil || size.Col == 0 || size.Row == 0 {
		return image.Point{}
	}

	return image.Pt(int(size.Xpixel/size.Col), int(size.Ypixel/size.Row))
}

func iconDrawer(k *graphics.Kitty) icons.Draw {
	type key struct {
		name, color string
		cols        int
	}
	cells := make(map[key]string)
	cell := cellPixels(screen.Fd())
	if cell.X == 0 || cell.Y == 0 {
		cell = image.Pt(defaultCellWidth, defaultCellHeight)
	}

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
		// Pierre Icons are drawn in black for the app to tint.
		svg = bytes.ReplaceAll(svg, []byte(`fill="black"`), []byte(`fill="`+color+`"`))
		icon, err := decode.ReadSVG(svg)
		if err != nil {
			return ""
		}

		// SetTarget scales the paths but oksvg keeps stroke widths in pixels.
		const side = 48
		for i := range icon.SVGPaths {
			icon.SVGPaths[i].LineWidth *= side / max(icon.ViewBox.W, icon.ViewBox.H)
		}

		img := decode.Rasterize(icon, side)
		// Kitty fits an image inside its cells, so an edge drawn for a 1:2 cell leaves gaps in a taller one.
		if cols == 1 && icon.ViewBox.H == 2*icon.ViewBox.W {
			img = decode.RasterizeTo(icon, max(1, side*cell.X/cell.Y), side)
		}
		// A square icon fills the width of its cells and sits on the middle of the text, which is above the middle of a cell.
		if cols > 1 && icon.ViewBox.H == icon.ViewBox.W {
			height := max(side, side*cell.Y/(cols*cell.X))
			top := min(height-side, max(0, int(float64(height)*textMiddle)-side/2))
			img = decode.RasterizeIn(icon, image.Pt(side, height), image.Rect(0, top, side, top+side))
		}
		cell := k.Lines(img, cols, 1, graphics.IconBase+uint32(len(cells)))[0]
		cells[id] = cell

		return cell
	}
}
