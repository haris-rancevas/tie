package routing_test

import (
	"image"
	"image/color"
	"image/gif"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/app/internal/testkit"
)

func writeGIF(t *testing.T, dir string) string {
	path := filepath.Join(dir, "demo.gif")
	f, err := os.Create(path)

	if err != nil {
		t.Fatal(err)
	}

	defer f.Close()
	frame := image.NewPaletted(image.Rect(0, 0, 4, 4), color.Palette{color.Black, color.White})
	gif.EncodeAll(f, &gif.GIF{Image: []*image.Paletted{frame, frame}, Delay: []int{10, 10}})

	return path
}

func TestOpeningAGIFOffersItsDefaultApp(t *testing.T) {
	m, dir, _ := testkit.Setup(t)
	var launched string
	m.Session.Launch = func(target string) error { launched = target; return nil }
	m.Session.AppFor = func(string) string { return "Preview" }
	path := writeGIF(t, dir)
	m.Session.Open(path)

	if m.Confirm == nil || !strings.Contains(testkit.ScreenText(m), "Open demo.gif in Preview?") {
		t.Fatalf("opening a GIF should offer Preview:\n%s", testkit.ScreenText(m))
	}

	m.Update(testkit.Key(tea.KeyEnter))

	if launched != path || m.Confirm != nil || m.Docs.Current() != nil && m.Docs.Current().Path == path {
		t.Fatalf("Open should hand the file to Preview without a tab, launched %q", launched)
	}

	launched = ""
	m.Session.Open(path)
	testkit.ClickText(t, m, "Cancel")

	if m.Confirm != nil || launched != "" {
		t.Fatal("Cancel should close the dialog and open nothing")
	}
}
