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
	viewerKey     = "viewer:"
	infoRows      = 2
	infoSeparator = "  ·  "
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
		anim   *animation
		err    error
	}
	videoMsg struct {
		viewer *Viewer
		stream *video
		frame  image.Image
		at     time.Duration
		err    error
	}
	videoTickMsg struct {
		viewer     *Viewer
		generation int
	}
	durationMsg struct {
		viewer   *Viewer
		duration time.Duration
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
	video      *video
	cache      rendered
	anim       *animation
	drawn      map[int][]string
	hidden     bool
	generation int
	cols, rows int
	elapsed    time.Duration
	duration   time.Duration
	ended      bool
	controls   controlsLayout
	scrubbing  bool
	scrub      float64
}

type releaser interface{ release(image.Image) }

type idForgetter interface{ forgetID(uint32) }

func Open(path string, renderer Renderer, cols, rows int) (*Viewer, tea.Cmd) {
	v := &Viewer{path: path, renderer: renderer, id: ImageID(viewerKey + path), playing: true, cache: rendered{frame: -1}}
	if KindOf(path) == Video {
		v.cols, v.rows = cols, rows-infoRows
		return v, v.startVideo()
	}
	return v, v.load()
}

func (v *Viewer) load() tea.Cmd {
	path := v.path
	return func() tea.Msg {
		if KindOf(path) == Animation {
			anim, frames, err := loadAnimation(path, Quality())
			return loadedMsg{v, frames, anim, err}
		}
		frames, err := Load(path)
		return loadedMsg{v, frames, nil, err}
	}
}

func (v *Viewer) loaded(msg loadedMsg) tea.Cmd {
	if msg.viewer != v {
		return nil
	}
	v.frames, v.anim, v.err = msg.frames, msg.anim, msg.err
	return v.schedule()
}

func (v *Viewer) startVideo() tea.Cmd {
	v.video, v.err = startVideo(v.path, v.cols, v.rows, 0)
	if v.err != nil {
		return nil
	}
	path := v.path
	probe := func() tea.Msg { return durationMsg{v, videoDuration(path)} }
	return tea.Batch(probe, v.nextVideoFrame())
}

func (v *Viewer) nextVideoFrame() tea.Cmd {
	stream := v.video
	return func() tea.Msg {
		frame, at, err := stream.next()
		return videoMsg{v, stream, frame, at, err}
	}
}

func (v *Viewer) Seek(to time.Duration) tea.Cmd {
	if v.video == nil {
		return nil
	}
	v.video.stop()
	v.video, v.err = startVideo(v.path, v.cols, v.rows, to)
	if v.err != nil {
		v.video = nil
		return nil
	}
	v.elapsed, v.ended = to, false
	v.generation++
	return v.nextVideoFrame()
}

func (v *Viewer) animated() bool { return len(v.frames) > 1 || v.video != nil }

func (v *Viewer) schedule() tea.Cmd {
	if !v.playing || v.hidden || len(v.frames) < 2 {
		return nil
	}
	generation := v.generation
	return tea.Tick(v.frames[v.current].Delay, func(time.Time) tea.Msg { return tickMsg{v, generation} })
}

// SetVisible pauses playback while the viewer's tab is not showing and resumes it after.
func (v *Viewer) SetVisible(visible bool) tea.Cmd {
	if v.hidden != visible {
		return nil
	}
	v.hidden = !visible
	v.generation++
	switch {
	case !visible || !v.playing:
		return nil
	case v.video != nil:
		return v.nextVideoFrame()
	}
	return v.schedule()
}

func (v *Viewer) Update(msg tea.Msg) (tea.Cmd, bool) {
	switch msg := msg.(type) {
	case tickMsg:
		return v.advance(msg), msg.viewer == v
	case videoMsg:
		return v.showVideoFrame(msg), msg.viewer == v
	case videoTickMsg:
		return v.videoTick(msg), msg.viewer == v
	case durationMsg:
		if msg.viewer == v {
			v.duration = msg.duration
		}
		return nil, msg.viewer == v
	case loadedMsg:
		return v.loaded(msg), msg.viewer == v
	}
	return nil, false
}

func (v *Viewer) advance(tick tickMsg) tea.Cmd {
	if tick.viewer != v || tick.generation != v.generation || !v.playing || v.hidden {
		return nil
	}
	v.current = (v.current + 1) % len(v.frames)
	return v.schedule()
}

func (v *Viewer) showVideoFrame(msg videoMsg) tea.Cmd {
	if msg.viewer != v || msg.stream != v.video {
		return nil
	}
	if msg.err != nil {
		v.playing, v.ended = false, true
		return nil
	}
	v.frames, v.elapsed = []Frame{{Image: msg.frame}}, msg.at
	v.cache.frame = -1
	if !v.playing || v.hidden {
		return nil
	}
	generation := v.generation
	return tea.Tick(videoFrameDelay, func(time.Time) tea.Msg { return videoTickMsg{v, generation} })
}

func (v *Viewer) videoTick(tick videoTickMsg) tea.Cmd {
	if tick.viewer != v || tick.generation != v.generation || !v.playing || v.hidden {
		return nil
	}
	return v.nextVideoFrame()
}

func (v *Viewer) TogglePlay() tea.Cmd {
	if !v.animated() {
		return nil
	}
	if v.ended {
		v.playing = true
		return v.Seek(0)
	}
	v.playing = !v.playing
	v.generation++
	if v.video != nil && v.playing {
		return v.nextVideoFrame()
	}
	return v.schedule()
}

func (v *Viewer) Close() {
	if v.video != nil {
		v.video.stop()
	}
	if store, ok := v.renderer.(idForgetter); ok {
		store.forgetID(v.id)
	}
	v.frames, v.anim, v.drawn, v.cache, v.playing = nil, nil, nil, rendered{frame: -1}, false
}

func (v *Viewer) View(width, height int) string {
	body := v.body(width, max(1, height-infoRows))
	footer := v.info(width)
	if v.video != nil {
		footer = v.controlsView(width, height-1)
	}
	return lipgloss.Place(width, height-infoRows, lipgloss.Center, lipgloss.Center, body) + "\n\n" + footer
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
	if v.anim != nil {
		return v.animationLines(width, height)
	}
	img := v.frames[v.current].Image
	cols, rows := fit(img.Bounds(), width, height)
	if v.cache.frame != v.current || v.cache.cols != cols || v.cache.rows != rows {
		v.cache = rendered{v.current, cols, rows, v.renderer.Lines(img, cols, rows, v.id)}
	}
	return v.cache.lines
}

// Each frame is built and sent once; afterwards only the lines pointing at its file are kept.
func (v *Viewer) animationLines(width, height int) []string {
	cols, rows := fit(v.anim.bounds(), width, height)
	if v.drawn == nil || v.cache.cols != cols || v.cache.rows != rows {
		if store, ok := v.renderer.(idForgetter); ok {
			store.forgetID(v.id)
		}
		v.drawn, v.cache.cols, v.cache.rows = map[int][]string{}, cols, rows
	}
	if lines, ok := v.drawn[v.current]; ok {
		return lines
	}
	img := v.anim.frame(v.current)
	lines := v.renderer.Lines(img, cols, rows, v.id)
	if store, ok := v.renderer.(releaser); ok {
		store.release(img)
	}
	v.drawn[v.current] = lines
	return lines
}

func (v *Viewer) info(width int) string {
	parts := append(v.facts(), fileSize(v.path)...)
	return lipgloss.PlaceHorizontal(width, lipgloss.Center, lipgloss.NewStyle().Foreground(theme.Muted).Render(strings.Join(parts, infoSeparator)))
}

func (v *Viewer) facts() []string {
	facts := []string{strings.ToUpper(strings.TrimPrefix(filepath.Ext(v.path), "."))}
	if size := v.size(); !size.Empty() && v.video == nil {
		facts = append(facts, fmt.Sprintf("%d × %d", size.Dx(), size.Dy()))
	}
	if len(v.frames) > 1 {
		facts = append(facts, fmt.Sprintf("%d frames", len(v.frames)))
	}
	return facts
}

func (v *Viewer) size() image.Rectangle {
	switch {
	case v.anim != nil:
		return v.anim.bounds()
	case len(v.frames) > 0 && v.frames[0].Image != nil:
		return v.frames[0].Image.Bounds()
	}
	return image.Rectangle{}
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
