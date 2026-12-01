package media

import (
	"hash/fnv"
	"image"
	"os"
	"strings"
	"sync"
)

type Renderer interface {
	Lines(img image.Image, cols, rows int, id uint32) []string
}

var kittyTerminals = map[string]bool{"ghostty": true, "wezterm": true, "kitty": true}

func detect(getenv func(string) string) Renderer {
	program := strings.ToLower(getenv("TERM_PROGRAM"))
	term := getenv("TERM")
	insideMultiplexer := getenv("TMUX") != "" || strings.HasPrefix(term, "screen")
	supported := kittyTerminals[program] || getenv("KITTY_WINDOW_ID") != "" || strings.Contains(term, "kitty") || strings.Contains(term, "ghostty")
	if supported && !insideMultiplexer {
		return newKitty()
	}
	return blocks{}
}

var detected = sync.OnceValue(func() Renderer { return detect(os.Getenv) })

func newKitty() *kittyPlaceholders {
	return &kittyPlaceholders{files: map[image.Image]stored{}, owned: map[uint32][]string{}}
}

func DefaultRenderer() Renderer { return detected() }

const imageIDMask = 0xffffff

func ImageID(key string) uint32 {
	hash := fnv.New32a()
	hash.Write([]byte(key))
	return max(1, hash.Sum32()&imageIDMask)
}
