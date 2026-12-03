package media

import (
	"encoding/base64"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"

	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/ansi/kitty"
)

const cacheFolder = "tie-media"

type kittyPlaceholders struct {
	written atomic.Int64
	mu      sync.Mutex
	files   map[image.Image]stored
	owned   map[uint32][]string
}

type stored struct{ path string }

func (k *kittyPlaceholders) Lines(img image.Image, cols, rows int, id uint32) []string {
	file, err := k.store(img, id)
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

func (k *kittyPlaceholders) store(img image.Image, id uint32) (stored, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if file, ok := k.files[img]; ok {
		return file, nil
	}
	file, err := k.write(img)
	if err == nil {
		k.files[img] = file
		k.owned[id] = append(k.owned[id], file.path)
	}
	return file, err
}

func (k *kittyPlaceholders) write(img image.Image) (stored, error) {
	folder := imageFolder()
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

// release lets go of an image's pixels; its file stays, since lines already sent refer to it.
func (k *kittyPlaceholders) release(img image.Image) {
	k.mu.Lock()
	defer k.mu.Unlock()
	delete(k.files, img)
}

func (k *kittyPlaceholders) forgetID(id uint32) {
	k.mu.Lock()
	defer k.mu.Unlock()
	gone := map[string]bool{}
	for _, path := range k.owned[id] {
		os.Remove(path)
		gone[path] = true
	}
	delete(k.owned, id)
	for img, file := range k.files {
		if gone[file.path] {
			delete(k.files, img)
		}
	}
}

func (k *kittyPlaceholders) Cleanup() {
	k.mu.Lock()
	defer k.mu.Unlock()
	for id, paths := range k.owned {
		for _, path := range paths {
			os.Remove(path)
		}
		delete(k.owned, id)
	}
	k.files = map[image.Image]stored{}
}

type cleaner interface{ Cleanup() }

// Cleanup removes the image files this run wrote for the terminal.
func Cleanup() {
	if renderer, ok := DefaultRenderer().(cleaner); ok {
		renderer.Cleanup()
	}
}

func imageFolder() string { return filepath.Join(os.TempDir(), cacheFolder) }

// RemoveLeftovers deletes image files from tie runs that ended without cleaning up, such as a crash.
func RemoveLeftovers() {
	folder := imageFolder()
	entries, _ := os.ReadDir(folder)
	for _, entry := range entries {
		owner, _, named := strings.Cut(entry.Name(), "-")
		if pid, err := strconv.Atoi(owner); named && err == nil && !running(pid) {
			os.Remove(filepath.Join(folder, entry.Name()))
		}
	}
}

func running(pid int) bool { return syscall.Kill(pid, 0) != syscall.ESRCH }
