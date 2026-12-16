package theme

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
)

// Mix moves a hex colour towards another by share, from 0 to 1. Colours that are not hex stay as they are.
func Mix(color, over lipgloss.Color, share float64) lipgloss.Color {
	var r, g, b, or, og, ob int

	if n, _ := fmt.Sscanf(string(color), "#%02x%02x%02x", &r, &g, &b); n != 3 {
		return color
	}

	if n, _ := fmt.Sscanf(string(over), "#%02x%02x%02x", &or, &og, &ob); n != 3 {
		return color
	}

	blend := func(c, o int) int { return int(float64(c)*(1-share) + float64(o)*share + 0.5) }

	return lipgloss.Color(fmt.Sprintf("#%02x%02x%02x", blend(r, or), blend(g, og), blend(b, ob)))
}
