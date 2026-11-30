package ui

import "testing"

func TestOverlay(t *testing.T) {
	base := "aaaaaaaaaa\nbbbbbbbbbb\ncccccccccc"
	got := Overlay(base, "XY\nZW", 3, 1)
	if want := "aaaaaaaaaa\nbbbXYbbbbb\ncccZWccccc"; got != want {
		t.Fatalf("got\n%s", got)
	}
	if got := Overlay(base, "XY", 9, 2); got != "aaaaaaaaaa\nbbbbbbbbbb\nccccccccc"+"XY" {
		t.Fatalf("right edge: %q", got)
	}
}
