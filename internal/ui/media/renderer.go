package media

import (
	"fmt"
	"image"
	"io"
	"os"
	"strings"
	"sync"

	"tie/internal/ui/media/internal/cells"

	"tie/internal/ui/media/internal/graphics"
)

type Renderer interface {
	Lines(img image.Image, cols, rows int, id uint32) []string
}

var kittyTerminals = map[string]bool{"ghostty": true, "wezterm": true, "kitty": true, "iterm.app": true}

const (
	ghosttyAnimatesMajor = 1
	ghosttyAnimatesMinor = 4
)

func detect(getenv func(string) string, out io.Writer) Renderer {
	program := strings.ToLower(getenv("TERM_PROGRAM"))
	term := getenv("TERM")
	insideMultiplexer := getenv("TMUX") != "" || strings.HasPrefix(term, "screen")
	supported := kittyTerminals[program] || getenv("KITTY_WINDOW_ID") != "" || strings.Contains(term, "kitty") || strings.Contains(term, "ghostty")

	if supported && !insideMultiplexer {
		k := graphics.NewKitty(out, animatesItself(program, getenv("TERM_PROGRAM_VERSION")))
		k.MediaFiles = program == "ghostty" || strings.Contains(term, "ghostty")

		return k
	}

	return cells.Blocks{}
}

type mediaViewer interface{ ShowsMediaFiles() bool }

func showsMediaFiles(r Renderer) bool {
	viewer, ok := r.(mediaViewer)

	return ok && viewer.ShowsMediaFiles()
}

func animatesItself(program, version string) bool {
	if program == "kitty" {
		return true
	}

	var major, minor int
	fmt.Sscanf(version, "%d.%d", &major, &minor)

	return program == "ghostty" && (major > ghosttyAnimatesMajor || major == ghosttyAnimatesMajor && minor >= ghosttyAnimatesMinor)
}

var detected = sync.OnceValue(func() Renderer { return detect(os.Getenv, screen) })

func DefaultRenderer() Renderer { return detected() }

func ShowsMediaFiles() bool { return showsMediaFiles(DefaultRenderer()) }

type cleaner interface{ Cleanup() }

func Cleanup() {
	if renderer, ok := DefaultRenderer().(cleaner); ok {
		renderer.Cleanup()
	}
}
