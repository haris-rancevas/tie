package cells

import (
	"image"
	"image/color"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestFitKeepsTheAspectRatioWithinTheBox(t *testing.T) {
	cols, rows := Fit(image.Rect(0, 0, 1600, 800), 40, 40)

	if cols != 40 || rows != 10 {
		t.Fatalf("wide image fit %dx%d", cols, rows)
	}

	cols, rows = Fit(image.Rect(0, 0, 400, 1600), 80, 20)

	if rows != 20 || cols != 10 {
		t.Fatalf("tall image fit %dx%d", cols, rows)
	}

	if cols, rows = Fit(image.Rect(0, 0, 16, 16), 80, 40); cols != 2 || rows != 1 {
		t.Fatalf("small images are not blown up, got %dx%d", cols, rows)
	}
}

func TestHalfBlocksPaintTwoPixelsPerCell(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{255, 0, 0, 255})
	img.Set(0, 1, color.RGBA{0, 0, 255, 255})
	lines := Blocks{}.Lines(img, 2, 1, 1)

	if len(lines) != 1 || ansi.StringWidth(lines[0]) != 2 || !strings.Contains(lines[0], "38;2;255;0;0") || !strings.Contains(lines[0], "48;2;0;0;255") {
		t.Fatalf("lines %q", lines)
	}
}
