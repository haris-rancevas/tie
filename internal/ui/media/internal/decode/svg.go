package decode

import (
	"bytes"
	"image"
	"os"
	"regexp"

	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
	"github.com/srwiley/scanFT"
)

var (
	shapes  = regexp.MustCompile(`<(?:path|rect|circle|ellipse|line|polyline|polygon)\b[^>]*>`)
	evenOdd = regexp.MustCompile(`fill-rule\s*[=:]\s*"?evenodd`)
)

// ReadSVG keeps each shape's fill-rule, which oksvg drops: it fills every shape even-odd.
func ReadSVG(data []byte) (*oksvg.SvgIcon, error) {
	icon, err := oksvg.ReadIconStream(bytes.NewReader(data), oksvg.IgnoreErrorMode)

	if err != nil {
		return nil, err
	}

	if found := shapes.FindAll(data, -1); len(found) == len(icon.SVGPaths) {
		for i, shape := range found {
			icon.SVGPaths[i].UseNonZeroWinding = !evenOdd.Match(shape)
		}
	}

	return icon, nil
}

func SVG(path string, side int) ([]Frame, error) {
	data, err := os.ReadFile(path)

	if err != nil {
		return nil, err
	}

	icon, err := ReadSVG(data)

	if err != nil {
		return nil, err
	}

	return []Frame{{Image: Rasterize(icon, side)}}, nil
}

func Rasterize(icon *oksvg.SvgIcon, side int) image.Image {
	w, h := svgSize(icon.ViewBox.W, icon.ViewBox.H, side)

	return RasterizeTo(icon, w, h)
}

// RasterizeTo stretches the icon to fill w by h.
func RasterizeTo(icon *oksvg.SvgIcon, w, h int) image.Image {
	return RasterizeIn(icon, image.Pt(w, h), image.Rect(0, 0, w, h))
}

// RasterizeIn draws the icon into the area of a transparent canvas.
func RasterizeIn(icon *oksvg.SvgIcon, size image.Point, area image.Rectangle) image.Image {
	w, h := size.X, size.Y
	icon.SetTarget(float64(area.Min.X), float64(area.Min.Y), float64(area.Dx()), float64(area.Dy()))
	canvas := image.NewRGBA(image.Rect(0, 0, w, h))
	// ScannerGV ignores fill-rule, which fills the holes of even-odd shapes such as a search lens.
	scanner := scanFT.NewScannerFT(w, h, scanFT.NewRGBAPainter(canvas))
	icon.Draw(rasterx.NewDasher(w, h, scanner), fullOpacity)

	return canvas
}

func svgSize(w, h float64, side int) (int, int) {
	if w <= 0 || h <= 0 {
		return side, side
	}

	scale := float64(side) / max(w, h)

	return max(1, int(w*scale)), max(1, int(h*scale))
}
