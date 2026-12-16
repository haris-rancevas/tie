package media

import (
	"fmt"
	"image"
	"strings"
	"sync"
	"time"

	"tie/internal/ui/media/internal/decode"
	"tie/internal/ui/media/internal/graphics"
)

// FrameShown asks for a redraw after a document GIF got its next frame.
type FrameShown struct{}

// Document GIFs play only while on screen. Each frame goes to a second image that is not on screen,
// then the next redraw points the placeholders at it, so the terminal never shows a half-sent frame.
type inlineGIFs struct {
	mu      sync.Mutex
	k       *graphics.Kitty
	redraw  func()
	placed  map[string]placement
	playing map[string]chan struct{}
	front   map[string]uint32
}

type placement struct {
	id         uint32
	size       image.Rectangle
	cols, rows int
}

var gifs = sync.OnceValue(func() *inlineGIFs {
	k, _ := DefaultRenderer().(*graphics.Kitty)

	return newInlineGIFs(k)
})

func newInlineGIFs(k *graphics.Kitty) *inlineGIFs {
	return &inlineGIFs{k: k, redraw: func() {}, placed: map[string]placement{}, playing: map[string]chan struct{}{}, front: map[string]uint32{}}
}

// OnFrame sets how a playing GIF asks for a redraw.
func OnFrame(redraw func()) {
	g := gifs()
	g.mu.Lock()
	defer g.mu.Unlock()
	g.redraw = redraw
}

func (g *inlineGIFs) place(path string, at placement) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.placed[path] = at
}

// PlayVisible plays the document GIFs on screen, stops the rest and points each at its latest frame.
func PlayVisible(screen string) string { return gifs().show(screen) }

func (g *inlineGIFs) show(screen string) string {
	if g.k == nil {
		return screen
	}

	g.mu.Lock()
	defer g.mu.Unlock()

	for path, at := range g.placed {
		stop, playing := g.playing[path]
		marker := graphics.Marker(at.id)
		visible := strings.Contains(screen, marker)

		switch {
		case visible && !playing:
			stop = make(chan struct{})
			g.playing[path] = stop
			go g.play(path, stop)
		case !visible && playing:
			close(stop)
			delete(g.playing, path)
			delete(g.front, path)
		}

		if front, ok := g.front[path]; visible && ok && front != at.id {
			screen = strings.ReplaceAll(screen, marker, graphics.Marker(front))
		}
	}

	return screen
}

// minInlineFrameGap caps a GIF in a document at about 12 frames a second. Each frame is sent to the terminal and
// redraws the screen, so a 25 fps screencast or two would make scrolling and hovering lag.
const minInlineFrameGap = 80 * time.Millisecond

func (g *inlineGIFs) play(path string, stop chan struct{}) {
	g.mu.Lock()
	at := g.placed[path]
	g.mu.Unlock()
	// Frames are drawn over the first one, so they keep its size.
	anim, frames, err := decode.OpenGIF(path, max(at.size.Dx(), at.size.Dy()))

	if err != nil || len(frames) < 2 {
		return
	}

	ids := [2]uint32{at.id, graphics.ImageID(fmt.Sprint(at.id, "#next"))}
	var shown *image.RGBA

	for i, n := 1, 1; ; i, n = (i+1)%len(frames), n+1 {
		wait := frames[(i+len(frames)-1)%len(frames)].Delay

		// Frames shorter than the gap are skipped rather than drawn, so the animation keeps its speed.
		for wait < minInlineFrameGap {
			i = (i + 1) % len(frames)
			wait += frames[(i+len(frames)-1)%len(frames)].Delay
		}

		select {
		case <-stop:
			return
		case <-time.After(wait):
		}

		shown = anim.FrameInto(i, shown)
		id := ids[n%2]
		g.mu.Lock()
		at = g.placed[path]
		g.mu.Unlock()
		g.k.Replace(shown, at.cols, at.rows, id)
		g.mu.Lock()
		g.front[path] = id
		redraw := g.redraw
		g.mu.Unlock()
		redraw()
	}
}
