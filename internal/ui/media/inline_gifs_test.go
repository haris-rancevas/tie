package media

import (
	"bytes"
	"fmt"
	"image"
	"strings"
	"sync"
	"testing"
	"time"

	"tie/internal/ui/media/internal/graphics"
	"tie/internal/ui/media/internal/testgif"
)

type lockedBuffer struct {
	mu  sync.Mutex
	out bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	return b.out.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()

	return b.out.String()
}

func (b *lockedBuffer) uploads() int { return strings.Count(b.String(), "a=T,") }

const frameWait = 300 * time.Millisecond

func TestADocumentGIFPlaysOnlyWhileOnScreen(t *testing.T) {
	var out lockedBuffer
	g := newInlineGIFs(graphics.NewKitty(&out, false))
	at := placement{id: 7, size: image.Rect(0, 0, 4, 4), cols: 2, rows: 1}
	g.place(testgif.Small(t), at)
	t.Cleanup(func() { g.show("") })

	g.show("nothing here")
	time.Sleep(frameWait)

	if out.uploads() != 0 {
		t.Fatal("a GIF off screen should not play")
	}

	screen := strings.Join(graphics.NewKitty(&bytes.Buffer{}, false).Lines(image.NewRGBA(at.size), at.cols, at.rows, at.id), "\n")
	g.show(screen)
	time.Sleep(frameWait)

	if out.uploads() == 0 {
		t.Fatal("a GIF on screen should get its next frames")
	}

	if !strings.Contains(out.String(), fmt.Sprintf("i=%d,", graphics.ImageID("7#next"))) {
		t.Fatal("frames should alternate with a second image")
	}

	g.show("")
	time.Sleep(frameWait / 3)
	stopped := out.uploads()
	time.Sleep(frameWait)

	if out.uploads() != stopped {
		t.Fatal("a GIF scrolled off screen should stop")
	}
}

func TestThePlaceholdersPointAtTheLatestFrame(t *testing.T) {
	g := newInlineGIFs(graphics.NewKitty(&bytes.Buffer{}, false))
	g.placed["a.gif"] = placement{id: 7}
	g.playing["a.gif"] = make(chan struct{})
	g.front["a.gif"] = 9

	if got := g.show("x" + graphics.Marker(7) + "y"); got != "x"+graphics.Marker(9)+"y" {
		t.Fatalf("got %q", got)
	}
}
