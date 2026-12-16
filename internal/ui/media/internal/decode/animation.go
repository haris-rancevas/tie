package decode

import (
	"image"
	"image/gif"
	"os"
	"time"

	"golang.org/x/image/draw"
)

type Animation struct {
	parts  *gifParts
	canvas *image.RGBA
	next   int
	side   int
}

func OpenGIF(path string, side int) (*Animation, []Frame, error) {
	data, err := os.ReadFile(path)

	if err != nil {
		return nil, nil, err
	}

	parts, err := splitGIF(data)

	if err != nil {
		return nil, nil, err
	}

	frames := make([]Frame, len(parts.frames))

	for i := range frames {
		frames[i].Delay = gifDelay(parts.delays[i])
	}

	return &Animation{parts: parts, side: side}, frames, nil
}

// FirstGIFFrame draws the first frame on the whole canvas, as the later frames are.
func FirstGIFFrame(path string, side int) ([]Frame, error) {
	anim, frames, err := OpenGIF(path, side)

	if err != nil || len(frames) == 0 {
		return nil, err
	}

	frames[0].Image = anim.Frame(0)

	return frames[:1], nil
}

// FitWithin shrinks the frames until all of them, as RGBA pixels, take no more than the given bytes.
func (a *Animation) FitWithin(bytes, frames int) {
	const bytesPerPixel, step = 4, 0.9

	for a.side > 1 {
		size := shrunkSize(a.Bounds(), a.side)

		if frames*size.Dx()*size.Dy()*bytesPerPixel <= bytes {
			return
		}

		a.side = int(float64(a.side) * step)
	}
}

func (a *Animation) Bounds() image.Rectangle {
	return image.Rect(0, 0, a.parts.width, a.parts.height)
}

func (a *Animation) Frame(i int) image.Image { return a.FrameInto(i, nil) }

func (a *Animation) FrameInto(i int, into *image.RGBA) *image.RGBA {
	if a.canvas == nil || i < a.next {
		a.canvas, a.next = image.NewRGBA(a.Bounds()), 0
	}

	var shown *image.RGBA

	for ; a.next <= i; a.next++ {
		paletted, disposal, err := a.parts.frame(a.next)

		if err != nil {
			continue
		}

		var before *image.RGBA

		if disposal == gif.DisposalPrevious {
			before = snapshot(a.canvas)
		}

		draw.Draw(a.canvas, paletted.Bounds(), paletted, paletted.Bounds().Min, draw.Over)

		if a.next == i {
			shown = shrunkInto(into, a.canvas, a.side)
		}

		dispose(a.canvas, before, paletted.Bounds(), disposal)
	}

	if shown == nil {
		shown = shrunkInto(into, a.canvas, a.side)
	}

	return shown
}

func dispose(canvas, before *image.RGBA, area image.Rectangle, disposal byte) {
	switch disposal {
	case gif.DisposalBackground:
		draw.Draw(canvas, area, image.Transparent, image.Point{}, draw.Src)
	case gif.DisposalPrevious:
		draw.Draw(canvas, canvas.Bounds(), before, image.Point{}, draw.Src)
	}
}

func shrunkInto(into, canvas *image.RGBA, side int) *image.RGBA {
	size := shrunkSize(canvas.Bounds(), side)

	if into == nil || into.Bounds() != size {
		into = image.NewRGBA(size)
	}

	if size == canvas.Bounds() {
		copy(into.Pix, canvas.Pix)
	} else {
		draw.NearestNeighbor.Scale(into, size, canvas, canvas.Bounds(), draw.Src, nil)
	}

	return into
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
