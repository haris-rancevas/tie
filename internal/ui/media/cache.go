package media

import (
	"fmt"
	"image"
	"os"
	"runtime/debug"
	"strings"
	"sync"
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

type imageStore interface{ Forget(image.Image) }

func Forget(path string, renderer Renderer) {
	decoded.Range(func(key, frames any) bool {
		if strings.HasPrefix(key.(string), path+"|") || strings.HasPrefix(key.(string), path+firstFrameKey+"|") {
			decoded.Delete(key)

			if store, ok := renderer.(imageStore); ok {
				for _, frame := range frames.([]Frame) {
					store.Forget(frame.Image)
				}
			}
		}

		return true
	})
	debug.FreeOSMemory()
}
