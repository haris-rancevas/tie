package decode

import (
	"image"

	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
)

func SVG(path string, side int) ([]Frame, error) {
	icon, err := oksvg.ReadIcon(path, oksvg.IgnoreErrorMode)

	if err != nil {
		return nil, err
	}

	return []Frame{{Image: Rasterize(icon, side)}}, nil
}

func Rasterize(icon *oksvg.SvgIcon, side int) image.Image {
	w, h := svgSize(icon.ViewBox.W, icon.ViewBox.H, side)
	icon.SetTarget(0, 0, float64(w), float64(h))
	canvas := image.NewRGBA(image.Rect(0, 0, w, h))
	scanner := rasterx.NewScannerGV(w, h, canvas, canvas.Bounds())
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
