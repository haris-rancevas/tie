package graphics

import (
	"bytes"
	"image"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/ansi/kitty"
)

func TestStillImagesGoToTheTerminalOnceAndAreDrawnAsPlaceholders(t *testing.T) {
	var out bytes.Buffer
	k := NewKitty(&out, false)
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	lines := k.Lines(img, 3, 2, 0x010203)

	if strings.Count(out.String(), "f=100") != 1 || strings.Contains(strings.Join(lines, ""), "\x1b_G") {
		t.Fatalf("the image goes to the terminal on its own, not inside the lines: %q", lines)
	}

	if strings.Count(lines[1], string(kitty.Placeholder)) != 3 || !strings.Contains(lines[1], "38;2;1;2;3") || ansi.StringWidth(lines[1]) != 3 {
		t.Fatalf("each row has one placeholder per column in the image id colour: %q", lines[1])
	}

	k.Lines(img, 3, 2, 0x010203)
	k.Lines(img, 30, 20, 0x010203)

	if strings.Count(out.String(), "f=100") != 1 || !strings.Contains(out.String(), "a=p") {
		t.Fatal("redrawing or resizing places the image again without resending it")
	}
}

func TestQuittingDeletesEveryImageSentToTheTerminal(t *testing.T) {
	var out bytes.Buffer
	k := NewKitty(&out, false)
	k.Lines(image.NewRGBA(image.Rect(0, 0, 4, 4)), 2, 1, 5)
	k.Cleanup()

	if !strings.Contains(out.String(), "a=d,d=I,i=5") {
		t.Fatal("quitting should drop the images tie sent")
	}
}
