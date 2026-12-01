package media

import (
	"fmt"
	"image"
	"image/gif"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"time"

	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
	_ "golang.org/x/image/bmp"
	"golang.org/x/image/draw"
	_ "golang.org/x/image/tiff"
	_ "golang.org/x/image/webp"
)

const (
	gifDelayUnit    = 10 * time.Millisecond
	defaultGIFDelay = 100 * time.Millisecond
	fullOpacity     = 1.0
)

type Frame struct {
	Image image.Image
	Delay time.Duration
}

var decoders = map[Kind]func(path string, side int) ([]Frame, error){
	Still:     decodeStill,
	Animation: decodeGIF,
	Vector:    decodeSVG,
}

func Load(path string) ([]Frame, error) {
	decode, ok := decoders[KindOf(path)]
	if !ok {
		return nil, fmt.Errorf("%s is not an image", path)
	}
	// Animations can take a gigabyte; the viewer owns their frames, so they go when it closes.
	if KindOf(path) == Animation {
		return decode(path, Quality())
	}
	return cached(path, decode)
}

var firstFrameDecoders = map[Kind]func(path string, side int) ([]Frame, error){
	Still:     decodeStill,
	Animation: decodeStill,
	Vector:    decodeSVG,
}

func LoadFirst(path string) (image.Image, error) {
	decode, ok := firstFrameDecoders[KindOf(path)]
	if !ok {
		return nil, fmt.Errorf("%s is not an image", path)
	}
	frames, err := cached(path+firstFrameKey, func(_ string, side int) ([]Frame, error) { return decode(path, side) })
	if err != nil || len(frames) == 0 {
		return nil, err
	}
	return frames[0].Image, nil
}

func decodeStill(path string, side int) ([]Frame, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	img, _, err := image.Decode(file)
	if err != nil {
		return nil, err
	}
	return []Frame{{Image: shrink(img, draw.ApproxBiLinear, side)}}, nil
}

func decodeGIF(path string, side int) ([]Frame, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	animation, err := gif.DecodeAll(file)
	if err != nil {
		return nil, err
	}
	return composite(animation, side), nil
}

func composite(animation *gif.GIF, side int) []Frame {
	bounds := image.Rect(0, 0, animation.Config.Width, animation.Config.Height)
	canvas := image.NewRGBA(bounds)
	frames := make([]Frame, len(animation.Image))
	for i, paletted := range animation.Image {
		var before *image.RGBA
		if i < len(animation.Disposal) && animation.Disposal[i] == gif.DisposalPrevious {
			before = snapshot(canvas)
		}
		draw.Draw(canvas, paletted.Bounds(), paletted, paletted.Bounds().Min, draw.Over)
		frames[i] = Frame{Image: shrunkCopy(canvas, side), Delay: gifDelay(animation.Delay[i])}
		dispose(canvas, before, paletted.Bounds(), animation.Disposal, i)
	}
	return frames
}

func dispose(canvas, before *image.RGBA, area image.Rectangle, disposal []byte, i int) {
	if i >= len(disposal) {
		return
	}
	switch disposal[i] {
	case gif.DisposalBackground:
		draw.Draw(canvas, area, image.Transparent, image.Point{}, draw.Src)
	case gif.DisposalPrevious:
		draw.Draw(canvas, canvas.Bounds(), before, image.Point{}, draw.Src)
	}
}

// The canvas keeps changing, so a frame that needs no shrinking still has to be copied.
func shrunkCopy(canvas *image.RGBA, side int) image.Image {
	if max(canvas.Bounds().Dx(), canvas.Bounds().Dy()) > side {
		return shrink(canvas, draw.NearestNeighbor, side)
	}
	return snapshot(canvas)
}

func snapshot(canvas *image.RGBA) *image.RGBA {
	copied := image.NewRGBA(canvas.Bounds())
	copy(copied.Pix, canvas.Pix)
	return copied
}

func gifDelay(hundredths int) time.Duration {
	if hundredths <= 0 {
		return defaultGIFDelay
	}
	return time.Duration(hundredths) * gifDelayUnit
}

func decodeSVG(path string, side int) ([]Frame, error) {
	icon, err := oksvg.ReadIcon(path, oksvg.IgnoreErrorMode)
	if err != nil {
		return nil, err
	}
	w, h := svgSize(icon.ViewBox.W, icon.ViewBox.H, side)
	icon.SetTarget(0, 0, float64(w), float64(h))
	canvas := image.NewRGBA(image.Rect(0, 0, w, h))
	scanner := rasterx.NewScannerGV(w, h, canvas, canvas.Bounds())
	icon.Draw(rasterx.NewDasher(w, h, scanner), fullOpacity)
	return []Frame{{Image: canvas}}, nil
}

func svgSize(w, h float64, side int) (int, int) {
	if w <= 0 || h <= 0 {
		return side, side
	}
	scale := float64(side) / max(w, h)
	return max(1, int(w*scale)), max(1, int(h*scale))
}
