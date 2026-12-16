package decode

import (
	"image"
	"image/color"
	"image/gif"
	"os"
	"path/filepath"
	"testing"
)

func TestAGIFsFirstFrameFillsTheWholeCanvas(t *testing.T) {
	palette := color.Palette{color.Black, color.White}
	canvas := image.Rect(0, 0, 40, 16)
	frame := image.NewPaletted(image.Rect(12, 4, 26, 12), palette)
	path := filepath.Join(t.TempDir(), "logo.gif")
	file, _ := os.Create(path)
	gif.EncodeAll(file, &gif.GIF{Image: []*image.Paletted{frame, frame}, Delay: []int{1, 1}, Disposal: []byte{0, 0}, Config: image.Config{Width: canvas.Dx(), Height: canvas.Dy(), ColorModel: palette}})
	file.Close()
	frames, err := FirstGIFFrame(path, 100)

	if err != nil || frames[0].Image.Bounds() != canvas {
		t.Fatalf("first frame %v, err %v, want the %v canvas", frames[0].Image.Bounds(), err, canvas)
	}
}

func TestALongAnimationShrinksToFitItsStorage(t *testing.T) {
	palette := color.Palette{color.Black, color.White}
	frame := image.NewPaletted(image.Rect(0, 0, 400, 200), palette)
	path := filepath.Join(t.TempDir(), "long.gif")
	file, _ := os.Create(path)
	gif.EncodeAll(file, &gif.GIF{Image: []*image.Paletted{frame, frame, frame, frame}, Delay: []int{1, 1, 1, 1}, Disposal: []byte{0, 0, 0, 0}})
	file.Close()
	anim, frames, err := OpenGIF(path, 400)

	if err != nil {
		t.Fatal(err)
	}

	const budget = 4 * 200 * 100 * 4
	anim.FitWithin(budget, len(frames))
	size := anim.Frame(0).Bounds()

	if len(frames)*size.Dx()*size.Dy()*4 > budget || size.Dx() < 150 {
		t.Fatalf("frames of %v for a budget of %d bytes", size, budget)
	}
}
