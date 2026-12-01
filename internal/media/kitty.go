package media

import (
	"encoding/base64"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/ansi/kitty"
)

const cacheFolder = "tie-media"

type kittyPlaceholders struct {
	written atomic.Int64
	mu      sync.Mutex
	files   map[image.Image]stored
}

type stored struct{ path string }

func (k *kittyPlaceholders) Lines(img image.Image, cols, rows int, id uint32) []string {
	file, err := k.store(img)
	if err != nil {
		return blocks{}.Lines(img, cols, rows, id)
	}
	transmit := ansi.KittyGraphics([]byte(base64.StdEncoding.EncodeToString([]byte(file.path))),
		"a=T", "q=2", "f=100", "t=f",
		"U=1", fmt.Sprintf("i=%d", id), fmt.Sprintf("c=%d", cols), fmt.Sprintf("r=%d", rows))
	color := fmt.Sprintf("\x1b[38;2;%d;%d;%dm", id>>16&0xff, id>>8&0xff, id&0xff)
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
	lines[0] = transmit + lines[0]
	return lines
}

func (k *kittyPlaceholders) store(img image.Image) (stored, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if file, ok := k.files[img]; ok {
		return file, nil
	}
	file, err := k.write(img)
	if err == nil {
		k.files[img] = file
	}
	return file, err
}

func (k *kittyPlaceholders) write(img image.Image) (stored, error) {
	folder := filepath.Join(os.TempDir(), cacheFolder)
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return stored{}, err
	}
	path := filepath.Join(folder, fmt.Sprintf("%d-%d.png", os.Getpid(), k.written.Add(1)))
	file, err := os.Create(path)
	if err != nil {
		return stored{}, err
	}
	defer file.Close()
	return stored{path}, fastPNG.Encode(file, img)
}

var fastPNG = png.Encoder{CompressionLevel: png.BestSpeed}

func (k *kittyPlaceholders) forget(img image.Image) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if file, ok := k.files[img]; ok {
		os.Remove(file.path)
		delete(k.files, img)
	}
}

func (k *kittyPlaceholders) Cleanup() {
	k.mu.Lock()
	defer k.mu.Unlock()
	for img, file := range k.files {
		os.Remove(file.path)
		delete(k.files, img)
	}
}

type cleaner interface{ Cleanup() }

// Cleanup removes the image files this run wrote for the terminal.
func Cleanup() {
	if renderer, ok := DefaultRenderer().(cleaner); ok {
		renderer.Cleanup()
	}
}
