package media

import (
	"fmt"
	"image"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"tie/internal/ui/media/internal/cells"
	"tie/internal/ui/media/internal/graphics"
	"tie/internal/ui/theme"
)

func (v *Viewer) info(width int) string {
	parts := append(v.facts(), fileSize(v.path)...)

	return lipgloss.PlaceHorizontal(width, lipgloss.Center, lipgloss.NewStyle().Foreground(theme.Muted).Render(strings.Join(parts, infoSeparator)))
}

func (v *Viewer) facts() []string {
	facts := []string{strings.ToUpper(strings.TrimPrefix(filepath.Ext(v.path), "."))}

	if size := v.size(); !size.Empty() {
		facts = append(facts, fmt.Sprintf("%d × %d", size.Dx(), size.Dy()))
	}

	if len(v.frames) > 1 {
		facts = append(facts, fmt.Sprintf("%d frames", len(v.frames)))
	}

	return facts
}

func (v *Viewer) size() image.Rectangle {
	switch {
	case !v.bounds.Empty():
		return v.bounds
	case v.anim != nil:
		return v.anim.Bounds()
	case len(v.frames) > 0 && v.frames[0].Image != nil:
		return v.frames[0].Image.Bounds()
	}

	return image.Rectangle{}
}

func fileSize(path string) []string {
	if stat, err := os.Stat(path); err == nil {
		return []string{humanSize(stat.Size())}
	}

	return nil
}

func humanSize(bytes int64) string {
	units := []string{"B", "KB", "MB", "GB"}
	size, unit := float64(bytes), 0

	for size >= bytesPerKB && unit < len(units)-1 {
		size /= bytesPerKB
		unit++
	}

	if unit == 0 {
		return fmt.Sprintf("%d %s", bytes, units[unit])
	}

	return fmt.Sprintf("%.1f %s", size, units[unit])
}

func RenderFile(path string, maxCols, maxRows int) ([]string, bool) {
	if KindOf(path) == NotMedia || KindOf(path) == Video {
		return nil, false
	}

	img, err := LoadFirst(path)

	if err != nil || img == nil {
		return nil, false
	}

	cols, rows := cells.Fit(img.Bounds(), maxCols, maxRows)

	return DefaultRenderer().Lines(img, cols, rows, graphics.ImageID(path)), cols > 0
}
