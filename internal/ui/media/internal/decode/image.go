package decode

import (
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"time"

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

func Still(path string, side int) ([]Frame, error) {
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

func GIF(path string, side int) ([]Frame, error) {
	anim, frames, err := OpenGIF(path, side)

	if err != nil {
		return nil, err
	}

	for i := range frames {
		frames[i].Image = anim.Frame(i)
	}

	return frames, nil
}

func shrink(img image.Image, scaler draw.Scaler, side int) image.Image {
	size := shrunkSize(img.Bounds(), side)

	if size == img.Bounds().Sub(img.Bounds().Min) {
		return img
	}

	small := image.NewRGBA(size)
	scaler.Scale(small, size, img, img.Bounds(), draw.Src, nil)

	return small
}

func shrunkSize(bounds image.Rectangle, side int) image.Rectangle {
	w, h := bounds.Dx(), bounds.Dy()
	longest := max(w, h)

	if longest <= side {
		return image.Rect(0, 0, w, h)
	}

	return image.Rect(0, 0, max(1, w*side/longest), max(1, h*side/longest))
}
