package media

import (
	"fmt"
	"image"
	"os"
	"strings"
	"sync"

	"golang.org/x/image/draw"
)

const firstFrameKey = "#first"

var decoded sync.Map

func cached(key string, decode func(path string, side int) ([]Frame, error)) ([]Frame, error) {
	path, _ := strings.CutSuffix(key, firstFrameKey)
	stat, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	side := Quality()
	id := fmt.Sprintf("%s|%d|%d|%d", key, stat.ModTime().UnixNano(), stat.Size(), side)
	if frames, ok := decoded.Load(id); ok {
		return frames.([]Frame), nil
	}
	frames, err := decode(path, side)
	if err == nil {
		decoded.Store(id, frames)
	}
	return frames, err
}

func shrink(img image.Image, scaler draw.Scaler, side int) image.Image {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	longest := max(w, h)
	if longest <= side {
		return img
	}
	small := image.NewRGBA(image.Rect(0, 0, max(1, w*side/longest), max(1, h*side/longest)))
	scaler.Scale(small, small.Bounds(), img, img.Bounds(), draw.Src, nil)
	return small
}
