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

func TestAGIFPlaysInItsTabWithoutAsking(t *testing.T) {
	m, dir, _ := testkit.Setup(t)
	path := writeGIF(t, dir)
	m.Session.Open(path)

	if m.Confirm != nil || m.Docs.Current().Path != path {
		t.Fatal("a GIF opens in a tab without a dialog")
	}
}

func TestAVideoTabOffersItsAppAndOpensItOnClickOrEnter(t *testing.T) {
	m, dir, _ := testkit.Setup(t)
	m.Update(tea.WindowSizeMsg{Width: 140, Height: 20})
	var launched []string
	m.Session.Launch = func(target string) error { launched = append(launched, target); return nil }
	m.Session.AppFor = func(string) string { return "QuickTime Player" }
	path := filepath.Join(dir, "clip.mp4")
	os.WriteFile(path, []byte("not decoded"), 0o644)
	m.Session.Open(path)

	if m.Confirm != nil || !strings.Contains(testkit.ScreenText(m), "Video files can't be played in tie.") || !strings.Contains(testkit.ScreenText(m), "Open in QuickTime Player") {
		t.Fatalf("the video's tab names its app instead of asking:\n%s", testkit.ScreenText(m))
	}

	testkit.ClickText(t, m, "Video files")

	if len(launched) != 0 {
		t.Fatal("only the button opens the video")
	}

	testkit.ClickText(t, m, "Open in QuickTime Player")
	m.Update(testkit.Key(tea.KeyEnter))

	if len(launched) != 2 || launched[0] != path || launched[1] != path {
		t.Fatalf("a click and Enter each open the video in its app, launched %q", launched)
	}
}
