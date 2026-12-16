package decode

import (
	"os"
	"testing"
)

func TestEvenOddPathsKeepTheirHoles(t *testing.T) {
	data, err := os.ReadFile("../../assets/search.svg")

	if err != nil {
		t.Fatal(err)
	}

	icon, err := ReadSVG(data)

	if err != nil {
		t.Fatal(err)
	}

	const side = 48
	lens := side * 7 / 16
	img := Rasterize(icon, side)

	if _, _, _, alpha := img.At(lens, lens).RGBA(); alpha != 0 {
		t.Fatalf("the middle of the search lens is painted, alpha %d", alpha)
	}
}

func TestOverlappingShapesWithoutAFillRuleStayFilled(t *testing.T) {
	const twoSquares = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><path d="M0 0H12V12H0Z M4 4H16V16H4Z" fill="black"/></svg>`
	icon, err := ReadSVG([]byte(twoSquares))

	if err != nil {
		t.Fatal(err)
	}

	const side, overlap = 48, 24
	if _, _, _, alpha := Rasterize(icon, side).At(overlap, overlap).RGBA(); alpha == 0 {
		t.Fatal("where the squares overlap the default nonzero rule should paint")
	}
}
