package media

import (
	"image"
	"os"
	"sync/atomic"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"tie/internal/ui/icons"
	"tie/internal/ui/media/internal/decode"
	"tie/internal/ui/media/internal/graphics"
	"tie/internal/ui/theme"
)

const (
	notShownHere = "This file can't be shown in this terminal."
	tooBig       = "This file is too big to open in "
	unsupported  = "This file's format isn't supported in "
	loading      = "Loading"
	appName      = "tie"
	openIn       = "Open in "
)

var notPlayable = map[Kind]string{Video: "Video files can't be played in ", Audio: "Audio files can't be played in "}

const (
	viewerKey     = "viewer:"
	animationKey  = "animation:"
	infoSeparator = " · "
	bytesPerKB    = 1024
)

type (
	tickMsg struct {
		viewer     *Viewer
		generation int
	}

	loadedMsg struct {
		viewer *Viewer
		frames []Frame
		anim   *decode.Animation
		err    error
	}

	sentMsg struct {
		viewer *Viewer
		ids    []uint32
	}
)

type rendered struct {
	frame      int
	cols, rows int
	lines      []string
}

type Viewer struct {
	path       string
	frames     []Frame
	current    int
	playing    bool
	err        error
	renderer   Renderer
	id         uint32
	cache      rendered
	anim       *decode.Animation
	drawn      map[int][]string
	hidden     bool
	generation int
	bounds     image.Rectangle
	sent       []uint32
	sequence   [][]string
	notice     string
	app        string
	sending    bool
	closed     atomic.Bool
}

type idForgetter interface{ ForgetID(uint32) }

// Open shows an image, unless it is bigger than maxBytes.
func Open(path string, renderer Renderer, maxBytes int64) (*Viewer, tea.Cmd) {
	v := &Viewer{path: path, renderer: renderer, id: graphics.ImageID(viewerKey + path), playing: true, cache: rendered{frame: -1}}

	switch {
	case PlaysElsewhere(path):
		v.notice = namedNotice(notPlayable[KindOf(path)])
	case !showsMediaFiles(renderer):
		v.notice, v.bounds = muted().Render(notShownHere), headerBounds(path)
	case tooBigToOpen(path, maxBytes):
		v.notice, v.bounds = namedNotice(tooBig), headerBounds(path)
	default:
		return v, v.load()
	}

	return v, nil
}

func muted() lipgloss.Style { return lipgloss.NewStyle().Foreground(theme.Muted) }

func Unsupported(path string) *Viewer {
	return &Viewer{path: path, id: graphics.ImageID(viewerKey + path), cache: rendered{frame: -1}, notice: namedNotice(unsupported)}
}

func tooBigToOpen(path string, maxBytes int64) bool {
	info, err := os.Stat(path)

	return err == nil && info.Size() > maxBytes
}

func loadingNotice() string { return icons.Label(icons.UI().Loading, loading) }

// OfferApp names the app a file tie can't play opens in, for the button under its notice.
func (v *Viewer) OfferApp(app string) {
	if PlaysElsewhere(v.path) {
		v.app = app
	}
}

func namedNotice(text string) string {
	return muted().Render(text) + muted().Bold(true).Render(appName) + muted().Render(".")
}

func headerBounds(path string) image.Rectangle {
	file, err := os.Open(path)

	if err != nil {
		return image.Rectangle{}
	}

	defer file.Close()
	config, _, err := image.DecodeConfig(file)

	if err != nil {
		return image.Rectangle{}
	}

	return image.Rect(0, 0, config.Width, config.Height)
}
