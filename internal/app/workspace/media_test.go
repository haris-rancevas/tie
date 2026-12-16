package workspace_test

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"tie/config"
	"tie/internal/app/internal/routing"
	"tie/internal/app/internal/testkit"
	"tie/internal/feature/settings"
	"tie/internal/ui/media"
)

func writeImage(t *testing.T, dir string) string {
	t.Helper()
	path := filepath.Join(dir, "logo.png")
	file, err := os.Create(path)

	if err != nil {
		t.Fatal(err)
	}

	png.Encode(file, image.NewRGBA(image.Rect(0, 0, 120, 60)))
	file.Close()

	return path
}

func TestImagesOpenInAViewerInsteadOfBeingRefused(t *testing.T) {
	m, dir, _ := testkit.Setup(t)
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	opened := m.Session.Open(writeImage(t, dir))

	imageTab := m.Docs.Current()

	if imageTab == nil || m.Docs.Viewer(imageTab) == nil {
		t.Fatalf("image not opened, status %q", m.Status)
	}

	testkit.Deliver(m, opened)

	if footer := testkit.StatusLine(m); !strings.Contains(footer, "PNG") || !strings.Contains(footer, "120 × 60") {
		t.Fatalf("the footer should describe the image: %q", footer)
	}

	m.Update(testkit.Key(tea.KeyCtrlW))

	if m.Docs.Viewer(imageTab) != nil {
		t.Fatal("closing the tab should drop its viewer")
	}
}

func TestMediaQualitySettingReachesTheDecoder(t *testing.T) {
	m := testkit.OpenA(t)
	defer media.SetQuality(config.Default().Settings.MediaQuality)
	s := m.Cfg.Settings
	s.MediaQuality = 480
	m.ApplySettings(s)

	if media.Quality() != 480 {
		t.Fatalf("media quality %d, want 480", media.Quality())
	}
}

func liveHeap() uint64 {
	runtime.GC()
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)

	return stats.HeapAlloc
}

func TestClosingAMarkdownTabFreesItsImages(t *testing.T) {
	m, dir, _ := testkit.Setup(t)
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	photo, err := os.Create(filepath.Join(dir, "photo.png"))

	if err != nil {
		t.Fatal(err)
	}

	if err := png.Encode(photo, image.NewRGBA(image.Rect(0, 0, 2000, 1500))); err != nil {
		t.Fatal(err)
	}

	if err := photo.Close(); err != nil {
		t.Fatal(err)
	}

	readme := filepath.Join(dir, "README.md")
	os.WriteFile(readme, []byte("![photo](photo.png)\n"), 0o644)
	before := liveHeap()

	testkit.Deliver(m, m.Session.Open(readme))
	m.View()
	m.Update(testkit.Key(tea.KeyCtrlW))

	if kept := int64(liveHeap()) - int64(before); kept > 1<<20 {
		t.Fatalf("closed preview still holds %d KB", kept>>10)
	}
}

func offersMediaQuality(m *routing.Model) (inPalette, inSettings bool) {
	m.Update(testkit.Key(tea.KeyCtrlP))
	testkit.TypeInto(m, ">media quality")
	inPalette = strings.Contains(testkit.ScreenText(m), "Media quality")
	m.Update(testkit.Key(tea.KeyEsc))
	m.OpenSettings()

	for _, option := range settings.Options(m.SupportedSettingsConfig()) {
		inSettings = inSettings || option.Key == "mediaQuality"
	}

	m.OpenSettings()

	return inPalette, inSettings
}

func TestMediaQualityIsOfferedOnlyWhereMediaFilesShow(t *testing.T) {
	m, _, _ := testkit.Setup(t)
	m.MediaFiles = false

	if inPalette, inSettings := offersMediaQuality(m); inPalette || inSettings {
		t.Fatalf("offered where media cannot show: palette %v, settings %v", inPalette, inSettings)
	}

	m.MediaFiles = true

	if inPalette, inSettings := offersMediaQuality(m); !inPalette || !inSettings {
		t.Fatalf("missing where media shows: palette %v, settings %v", inPalette, inSettings)
	}
}

func TestOpeningABinaryFileShowsThatItsFormatIsNotSupported(t *testing.T) {
	m, dir, _ := testkit.Setup(t)
	m.Update(tea.WindowSizeMsg{Width: 140, Height: 30})
	path := filepath.Join(dir, "app.test")
	os.WriteFile(path, []byte{0x7f, 'E', 'L', 'F', 0, 1, 2}, 0o755)
	testkit.Deliver(m, m.Session.Open(path))

	if e := m.Docs.Current(); e == nil || e.Path != path || !strings.Contains(testkit.ScreenText(m), "This file's format isn't supported in tie.") {
		t.Fatalf("a binary file should open a tab saying its format isn't supported:\n%s", testkit.ScreenText(m))
	}
}
