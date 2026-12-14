package decode

import (
	"bytes"
	"image"
	"image/gif"
	"os"
	"testing"

	"tie/internal/ui/media/internal/testgif"
)

func samePixels(a, b *image.Paletted) bool {
	return a.Rect == b.Rect && bytes.Equal(a.Pix, b.Pix) && len(a.Palette) == len(b.Palette)
}

func eachFrameDecodesOnItsOwn(t *testing.T, path string) {
	t.Helper()
	data, _ := os.ReadFile(path)
	whole, err := gif.DecodeAll(bytes.NewReader(data))

	if err != nil {
		t.Fatal(err)
	}

	parts, err := splitGIF(data)

	if err != nil {
		t.Fatal(err)
	}

	if len(parts.frames) != len(whole.Image) {
		t.Fatalf("%s: split into %d frames, want %d (%v)", path, len(parts.frames), len(whole.Image), err)
	}

	for i := range whole.Image {
		frame, disposal, err := parts.frame(i)

		if err != nil || !samePixels(frame, whole.Image[i]) || disposal != whole.Disposal[i] || parts.delays[i] != whole.Delay[i] {
			t.Fatalf("%s: frame %d differs from the whole decode (%v)", path, i, err)
		}
	}
}

func TestEachGIFFrameDecodesOnItsOwnLikeTheWholeFile(t *testing.T) {
	eachFrameDecodesOnItsOwn(t, testgif.Small(t))
	eachFrameDecodesOnItsOwn(t, testgif.Screencast(t))
}

func TestABrokenGIFIsAnErrorNotACrash(t *testing.T) {
	data, _ := os.ReadFile(testgif.Small(t))

	for cut := range len(data) - 1 {
		splitGIF(data[:cut])
	}
}
