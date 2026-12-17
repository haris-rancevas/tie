package minimap

import (
	"cmp"
	"image"
	"image/color"
	"unicode"

	"github.com/charmbracelet/lipgloss"
	"github.com/lucasb-eyer/go-colorful"

	"tie/internal/core/git"
	"tie/internal/ui/theme"
)

const (
	Cols        = 12
	Gap         = 1
	Width       = Cols + Gap
	LinesPerRow = 4
	pxPerCol    = 8
	pxPerRow    = 16
	linePitch   = pxPerRow / LinesPerRow
	charHeight  = linePitch / 2
	gitBarWidth = 2
	codeLeft    = gitBarWidth + 1
	codeAlpha   = 0xc0
)

type Map struct {
	Lines      [][]rune
	Height     int
	TabWidth   int
	FirstShown int
	LastShown  int
	Color      func(row, col int) lipgloss.Color
	Git        map[int]git.LineChange
}

func (m Map) capacity() int { return m.Height * LinesPerRow }

func (m Map) shownCount() int { return m.LastShown - m.FirstShown + 1 }

func (m Map) Top() int {
	n := len(m.Lines)

	if n <= m.capacity() {
		return 0
	}

	return min(n-m.capacity(), m.FirstShown*(n-m.capacity())/max(1, n-m.shownCount()))
}

func (m Map) Rows() int { return min(m.Height, ceilDiv(len(m.Lines)-m.Top(), LinesPerRow)) }

func (m Map) LineAt(y int) int { return min(len(m.Lines)-1, m.Top()+max(0, y)*LinesPerRow) }

func (m Map) Slider() (top, bottom int) {
	top = (m.FirstShown - m.Top()) / LinesPerRow

	return top, top + ceilDiv(m.shownCount(), LinesPerRow) - 1
}

func (m Map) FirstShownForSlider(row int) int {
	n := len(m.Lines)
	first := max(0, row) * LinesPerRow

	if n > m.capacity() {
		first = max(0, row) * (n - m.shownCount()) / max(1, m.Rows()-ceilDiv(m.shownCount(), LinesPerRow))
	}

	return min(first, max(0, n-m.shownCount()))
}

func (m Map) Image() image.Image {
	rows := m.Rows()
	img := image.NewRGBA(image.Rect(0, 0, Cols*pxPerCol, max(1, rows)*pxPerRow))
	m.paintSlider(img)
	palette := map[lipgloss.Color]color.RGBA{}

	for i := range rows * LinesPerRow {
		if line := m.Top() + i; line < len(m.Lines) {
			m.paintLine(img, line, i*linePitch, palette)
		}
	}

	return img
}

func (m Map) paintSlider(img *image.RGBA) {
	top, bottom := m.Slider()
	fill(img, image.Rect(0, top*pxPerRow, img.Bounds().Dx(), (bottom+1)*pxPerRow), rgba(theme.SelBg, 0xff))
}

func (m Map) paintLine(img *image.RGBA, line, y int, palette map[lipgloss.Color]color.RGBA) {
	var ink *color.RGBA

	if change, changed := m.Git[line]; changed && change != git.Unchanged {
		rule := theme.GitRule(change.String())
		fill(img, image.Rect(0, y, gitBarWidth, y+linePitch), rgba(rule, 0xff))

		if m.onSlider(line) && (change == git.LineAdded || change == git.LineModified) {
			fill(img, image.Rect(gitBarWidth, y, img.Bounds().Dx(), y+linePitch), rgba(rule, 0xff))
			shade := sliderShade(rule)
			ink = &shade
		}
	}

	x := 0

	for col, r := range m.Lines[line] {
		at := codeLeft + x
		x += m.width(r, x)

		if at >= img.Bounds().Dx() {
			return
		}

		if unicode.IsSpace(r) {
			continue
		}

		if ink != nil {
			fill(img, image.Rect(at, y, at+1, y+charHeight), *ink)

			continue
		}

		shade := m.Color(line, col)

		if _, known := palette[shade]; !known {
			palette[shade] = rgba(cmp.Or(shade, theme.Fg), codeAlpha)
		}

		fill(img, image.Rect(at, y, at+1, y+charHeight), palette[shade])
	}
}

func (m Map) onSlider(line int) bool {
	top, bottom := m.Slider()
	row := (line - m.Top()) / LinesPerRow

	return row >= top && row <= bottom
}

func (m Map) width(r rune, x int) int {
	if r == '\t' {
		return max(1, m.TabWidth-x%max(1, m.TabWidth))
	}

	return 1
}

func fill(img *image.RGBA, r image.Rectangle, c color.RGBA) {
	r = r.Intersect(img.Bounds())

	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			img.SetRGBA(x, y, c)
		}
	}
}

func sliderShade(change lipgloss.Color) color.RGBA {
	hue, chroma, _ := colorfulOf(change).Hcl()
	_, _, lightness := colorfulOf(theme.SelBg).Hcl()
	r, g, b := colorful.Hcl(hue, chroma, lightness).Clamped().RGB255()

	return color.RGBA{r, g, b, 0xff}
}

func colorfulOf(c lipgloss.Color) colorful.Color {
	parsed, _ := colorful.Hex(string(c))

	return parsed
}

func rgba(c lipgloss.Color, alpha uint8) color.RGBA {
	parsed, err := colorful.Hex(string(c))

	if err != nil {
		return color.RGBA{}
	}

	r, g, b := parsed.RGB255()

	return color.RGBA{R: premultiply(r, alpha), G: premultiply(g, alpha), B: premultiply(b, alpha), A: alpha}
}

func premultiply(v, alpha uint8) uint8 { return uint8(int(v) * int(alpha) / 0xff) }

func ceilDiv(a, b int) int { return (a + b - 1) / max(1, b) }
