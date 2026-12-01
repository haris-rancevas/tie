package media

import (
	"fmt"
	"image"
	"os"
	"path/filepath"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"tie/internal/theme"
)

const (
	infoRows      = 2
	infoSeparator = "  ·  "
	bytesPerKB    = 1024
)

type (
	tickMsg   struct{ viewer *Viewer }
	loadedMsg struct {
		viewer *Viewer
		frames []Frame
		err    error
	}
	videoMsg struct {
		viewer *Viewer
		frame  image.Image
		err    error
	}
)

type rendered struct {
	frame      int
	cols, rows int
	lines      []string
}

type Viewer struct {
	path     string
	frames   []Frame
	current  int
	playing  bool
	err      error
	renderer Renderer
	id       uint32
	video    *video
	cache    rendered
}

func Open(path string, renderer Renderer, cols, rows int) (*Viewer, tea.Cmd) {
	v := &Viewer{path: path, renderer: renderer, id: ImageID(path), playing: true, cache: rendered{frame: -1}}
	if KindOf(path) == Video {
		return v, v.startVideo(cols, rows-infoRows)
	}
	return v, v.load()
}

func (v *Viewer) load() tea.Cmd {
	path := v.path
	return func() tea.Msg {
		frames, err := Load(path)
		return loadedMsg{v, frames, err}
	}
}

func (v *Viewer) loaded(msg loadedMsg) tea.Cmd {
	if msg.viewer != v {
		return nil
	}
	v.frames, v.err = msg.frames, msg.err
	return v.schedule()
}

func (v *Viewer) startVideo(cols, rows int) tea.Cmd {
	v.video, v.err = startVideo(v.path, cols, rows)
	if v.err != nil {
		return nil
	}
	return v.nextVideoFrame()
}

func (v *Viewer) nextVideoFrame() tea.Cmd {
	stream := v.video
	return func() tea.Msg {
		frame, err := stream.next()
		return videoMsg{v, frame, err}
	}
}

func (v *Viewer) animated() bool { return len(v.frames) > 1 || v.video != nil }

func (v *Viewer) schedule() tea.Cmd {
	if !v.playing || len(v.frames) < 2 {
		return nil
	}
	return tea.Tick(v.frames[v.current].Delay, func(time.Time) tea.Msg { return tickMsg{v} })
}

func (v *Viewer) Update(msg tea.Msg) (tea.Cmd, bool) {
	switch msg := msg.(type) {
	case tickMsg:
		return v.advance(msg.viewer), msg.viewer == v
	case videoMsg:
		return v.showVideoFrame(msg), msg.viewer == v
	case loadedMsg:
		return v.loaded(msg), msg.viewer == v
	}
	return nil, false
}

func (v *Viewer) advance(from *Viewer) tea.Cmd {
	if from != v || !v.playing {
		return nil
	}
	v.current = (v.current + 1) % len(v.frames)
	return v.schedule()
}

func (v *Viewer) showVideoFrame(msg videoMsg) tea.Cmd {
	if msg.viewer != v || msg.err != nil {
		return nil
	}
	v.frames = []Frame{{Image: msg.frame}}
	v.cache.frame = -1
	if !v.playing {
		return nil
	}
	return tea.Tick(videoFrameDelay, func(time.Time) tea.Msg { return v.nextVideoFrame()() })
}

func (v *Viewer) TogglePlay() tea.Cmd {
	if !v.animated() {
		return nil
	}
	v.playing = !v.playing
	if v.video != nil && v.playing {
		return v.nextVideoFrame()
	}
	return v.schedule()
}

func (v *Viewer) Close() {
	if v.video != nil {
		v.video.stop()
	}
	if store, ok := v.renderer.(imageStore); ok {
		for _, frame := range v.frames {
			store.forget(frame.Image)
		}
	}
	v.frames, v.cache = nil, rendered{frame: -1}
}

func (v *Viewer) View(width, height int) string {
	body := v.body(width, max(1, height-infoRows))
	return lipgloss.Place(width, height-infoRows, lipgloss.Center, lipgloss.Center, body) + "\n\n" + v.info(width)
}

func (v *Viewer) body(width, height int) string {
	if v.err != nil {
		return lipgloss.NewStyle().Foreground(theme.Muted).Render(v.err.Error())
	}
	if len(v.frames) == 0 {
		return ""
	}
	return strings.Join(v.lines(width, height), "\n")
}

func (v *Viewer) lines(width, height int) []string {
	img := v.frames[v.current].Image
	cols, rows := fit(img.Bounds(), width, height)
	if v.cache.frame != v.current || v.cache.cols != cols || v.cache.rows != rows {
		v.cache = rendered{v.current, cols, rows, v.renderer.Lines(img, cols, rows, v.id)}
	}
	return v.cache.lines
}

func (v *Viewer) info(width int) string {
	parts := append(v.facts(), fileSize(v.path)...)
	return lipgloss.PlaceHorizontal(width, lipgloss.Center, lipgloss.NewStyle().Foreground(theme.Muted).Render(strings.Join(parts, infoSeparator)))
}

func (v *Viewer) facts() []string {
	facts := []string{strings.ToUpper(strings.TrimPrefix(filepath.Ext(v.path), "."))}
	if len(v.frames) > 0 && v.video == nil {
		size := v.frames[0].Image.Bounds()
		facts = append(facts, fmt.Sprintf("%d × %d", size.Dx(), size.Dy()))
	}
	if len(v.frames) > 1 {
		facts = append(facts, fmt.Sprintf("%d frames", len(v.frames)))
	}
	return facts
}

func fileSize(path string) []string {
	if stat, err := os.Stat(path); err == nil {
		return []string{humanSize(stat.Size())}
	}
	return nil
}

func humanSize(bytes int64) string {
	units := []string{"B", "KB", "MB", "GB"}
	size, unit := float64(bytes), 0
	for size >= bytesPerKB && unit < len(units)-1 {
		size /= bytesPerKB
		unit++
	}
	if unit == 0 {
		return fmt.Sprintf("%d %s", bytes, units[unit])
	}
	return fmt.Sprintf("%.1f %s", size, units[unit])
}

func RenderFile(path string, maxCols, maxRows int) ([]string, bool) {
	if KindOf(path) == NotMedia || KindOf(path) == Video {
		return nil, false
	}
	img, err := LoadFirst(path)
	if err != nil || img == nil {
		return nil, false
	}
	cols, rows := fit(img.Bounds(), maxCols, maxRows)
	return DefaultRenderer().Lines(img, cols, rows, ImageID(path)), cols > 0
}
