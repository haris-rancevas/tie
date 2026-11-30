package media

import (
	"encoding/base64"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"

	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/ansi/kitty"
)

const cacheFolder = "ide-media"

type kittyPlaceholders struct {
	written atomic.Int64
}

func (k *kittyPlaceholders) Lines(img image.Image, cols, rows int, id uint32) []string {
	path, err := k.store(img, id)
	if err != nil {
		return blocks{}.Lines(img, cols, rows, id)
	}
	transmit := ansi.KittyGraphics([]byte(base64.StdEncoding.EncodeToString([]byte(path))),
		"a=T", "q=2", "f=100", "t=f", "U=1", fmt.Sprintf("i=%d", id), fmt.Sprintf("c=%d", cols), fmt.Sprintf("r=%d", rows))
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

func (k *kittyPlaceholders) store(img image.Image, id uint32) (string, error) {
	folder := filepath.Join(os.TempDir(), cacheFolder)
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return "", err
	}
	path := filepath.Join(folder, fmt.Sprintf("%d-%d.png", id, k.written.Add(1)))
	file, err := os.Create(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	return path, png.Encode(file, img)
}
