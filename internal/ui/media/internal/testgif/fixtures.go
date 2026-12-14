package testgif

import (
	"image"
	"image/color"
	"image/color/palette"
	"image/gif"
	"os"
	"path/filepath"
	"testing"
)

func Small(t *testing.T) string {
	t.Helper()
	palette := color.Palette{color.Black, color.White}
	animation := &gif.GIF{Delay: []int{1, 1}, Disposal: []byte{0, 0}, Config: image.Config{Width: 4, Height: 4}}

	for range 2 {
		animation.Image = append(animation.Image, image.NewPaletted(image.Rect(0, 0, 4, 4), palette))
	}

	path := filepath.Join(t.TempDir(), "anim.gif")
	file, _ := os.Create(path)
	gif.EncodeAll(file, animation)
	file.Close()

	return path
}

const (
	screencastWidth       = 1400
	screencastHeight      = 862
	screencastFrames      = 32
	screencastInset       = 33
	screencastRegionShare = 4
)

var screencastDisposals = []byte{gif.DisposalNone, gif.DisposalBackground}

func Screencast(t *testing.T) string {
	t.Helper()
	animation := &gif.GIF{Config: image.Config{Width: screencastWidth, Height: screencastHeight}}
	region := image.Pt(screencastWidth/screencastRegionShare, screencastHeight/screencastRegionShare)

	for i := range screencastFrames {
		bounds := image.Rect(0, 0, screencastWidth, screencastHeight)

		if i > 0 {
			corner := image.Pt(screencastInset*i%(screencastWidth-region.X), screencastInset*i%(screencastHeight-region.Y))
			bounds = image.Rectangle{corner, corner.Add(region)}
		}

		frame := image.NewPaletted(bounds, palette.Plan9)

		for p := range frame.Pix {
			frame.Pix[p] = uint8(p/frame.Stride/screencastInset + i)
		}

		animation.Image = append(animation.Image, frame)
		animation.Delay = append(animation.Delay, i+1)
		animation.Disposal = append(animation.Disposal, screencastDisposals[i%len(screencastDisposals)])
	}

	path := filepath.Join(t.TempDir(), "screencast.gif")
	file, err := os.Create(path)

	if err != nil {
		t.Fatal(err)
	}

	defer file.Close()

	if err := gif.EncodeAll(file, animation); err != nil {
		t.Fatal(err)
	}

	return path
}
