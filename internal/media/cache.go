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

func cached(key string, decode func(path string) ([]Frame, error)) ([]Frame, error) {
	path, _ := strings.CutSuffix(key, firstFrameKey)
	stat, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	id := fmt.Sprintf("%s|%d|%d", key, stat.ModTime().UnixNano(), stat.Size())
	if frames, ok := decoded.Load(id); ok {
		return frames.([]Frame), nil
	}
	frames, err := decode(path)
	if err == nil {
		decoded.Store(id, frames)
	}
	return frames, err
}

func shrink(img image.Image, scaler draw.Scaler) image.Image {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	longest := max(w, h)
	if longest <= maxPixelSide {
		return img
	}
	small := image.NewRGBA(image.Rect(0, 0, max(1, w*maxPixelSide/longest), max(1, h*maxPixelSide/longest)))
	scaler.Scale(small, small.Bounds(), img, img.Bounds(), draw.Src, nil)
	return small
}
