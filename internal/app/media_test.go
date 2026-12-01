package app

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"tie/config"
	"tie/internal/media"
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
	m, dir, _ := setup(t)
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	opened := m.Open(writeImage(t, dir))
	if m.activeEditor() == nil || m.viewer(m.activeEditor()) == nil {
		t.Fatalf("image not opened, status %q", m.status)
	}
	deliver(m, opened)
	if screen := screenText(m); !strings.Contains(screen, "PNG") || !strings.Contains(screen, "120 × 60") {
		t.Fatalf("viewer facts missing:\n%s", screen)
	}
	m.Update(key(tea.KeyCtrlW))
	if len(m.viewers) != 0 {
		t.Fatal("closing the tab should drop its viewer")
	}
}

func deliver(m *Model, cmd tea.Cmd) {
	if cmd == nil {
		return
	}
	switch msg := cmd().(type) {
	case tea.BatchMsg:
		for _, c := range msg {
			deliver(m, c)
		}
	case nil:
	default:
		m.Update(msg)
	}
}

func TestMediaQualitySettingReachesTheDecoder(t *testing.T) {
	m := openA(t)
	defer media.SetQuality(config.Default().Settings.MediaQuality)
	s := m.cfg.Settings
	s.MediaQuality = 480
	m.applySettings(s)
	if media.Quality() != 480 {
		t.Fatalf("media quality %d, want 480", media.Quality())
	}
}
