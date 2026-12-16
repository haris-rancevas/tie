package graphics

import (
	"fmt"
	"hash/fnv"
	"image"
	"io"
	"strings"
	"sync"

	"github.com/charmbracelet/x/ansi/kitty"
)

const kittyChunk = 4096

type Kitty struct {
	out          io.Writer
	Animates     bool
	MediaFiles   bool
	mu           sync.Mutex
	sent         map[uint32]placed
	frameBuffers commandBuffers
}

type placed struct {
	img        image.Image
	cols, rows int
}

func NewKitty(out io.Writer, animates bool) *Kitty {
	return &Kitty{out: out, Animates: animates, MediaFiles: true, sent: map[uint32]placed{}}
}

func (k *Kitty) ShowsMediaFiles() bool { return k.MediaFiles }

func (k *Kitty) Lines(img image.Image, cols, rows int, id uint32) []string {
	k.mu.Lock()
	defer k.mu.Unlock()
	was, known := k.sent[id]

	switch {
	case known && was.img == img:
		k.place(id, cols, rows, was)
	default:
		k.send(fmt.Sprintf("a=T,U=1,f=100,i=%d,c=%d,r=%d", id, cols, rows), encodePNG(img))
	}

	k.sent[id] = placed{img, cols, rows}

	return placeholderLines(id, cols, rows)
}

func (k *Kitty) place(id uint32, cols, rows int, was placed) {
	if was.cols == cols && was.rows == rows {
		return
	}

	k.send(fmt.Sprintf("a=d,d=i,i=%d", id), nil)
	k.send(fmt.Sprintf("a=p,U=1,i=%d,c=%d,r=%d", id, cols, rows), nil)
}

// Replace sends a new picture for an image, even when the same buffer was sent before.
func (k *Kitty) Replace(img image.Image, cols, rows int, id uint32) {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.send(fmt.Sprintf("a=T,U=1,f=100,i=%d,c=%d,r=%d", id, cols, rows), encodePNG(img))
	k.sent[id] = placed{cols: cols, rows: rows}
}

// Marker starts every placeholder row of the image.
func Marker(id uint32) string {
	return fmt.Sprintf("\x1b[38;2;%d;%d;%dm", id>>16&0xff, id>>8&0xff, id&0xff)
}

func placeholderLines(id uint32, cols, rows int) []string {
	color := Marker(id)
	lines := make([]string, rows)

	for row := range lines {
		var line strings.Builder
		line.WriteString(color)

		for col := range cols {
			line.WriteRune(kitty.Placeholder)
			line.WriteRune(kitty.Diacritic(row))
			line.WriteRune(kitty.Diacritic(col))
		}

		lines[row] = line.String() + "\x1b[39m"
	}

	return lines
}

// Reserve the last 256 truecolor IDs for UI icons.
const IconBase = 0xffff00

func ImageID(key string) uint32 {
	hash := fnv.New32a()
	hash.Write([]byte(key))

	return max(1, hash.Sum32()%IconBase)
}
