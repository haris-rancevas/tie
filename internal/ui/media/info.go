package media

import (
	"fmt"
	"image"
	"os"
	"path/filepath"
	"strings"

	"tie/internal/ui/media/internal/cells"
	"tie/internal/ui/media/internal/graphics"
)

// Facts describe the file for the footer: its type, size in pixels, frames and size on disk.
func (v *Viewer) Facts() string {
	return strings.Join(append(v.facts(), fileSize(v.path)...), infoSeparator)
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
	id := graphics.ImageID(path)
	lines := DefaultRenderer().Lines(img, cols, rows, id)

	if KindOf(path) == Animation {
		gifs().place(path, placement{id, img.Bounds(), cols, rows})
	}

	return lines, cols > 0
}

func Picture(img image.Image, cols, rows int, key string) []string {
	return DefaultRenderer().Lines(img, cols, rows, graphics.ImageID(key))
}
