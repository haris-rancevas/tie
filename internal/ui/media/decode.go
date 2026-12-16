package media

import (
	"fmt"
	"image"

	"tie/internal/ui/media/internal/decode"
)

type Frame = decode.Frame

var decoders = map[Kind]func(path string, side int) ([]Frame, error){
	Still:     decode.Still,
	Animation: decode.GIF,
	Vector:    decode.SVG,
	Converted: decode.Converted,
}

func Load(path string) ([]Frame, error) {
	decode, ok := decoders[KindOf(path)]

	if !ok {
		return nil, fmt.Errorf("%s is not an image", path)
	}

	if KindOf(path) == Animation {
		return decode(path, Quality())
	}

	return cached(path, decode)
}

var firstFrameDecoders = map[Kind]func(path string, side int) ([]Frame, error){
	Still:     decode.Still,
	Animation: decode.FirstGIFFrame,
	Vector:    decode.SVG,
	Converted: decode.Converted,
}

func LoadFirst(path string) (image.Image, error) {
	decode, ok := firstFrameDecoders[KindOf(path)]

	if !ok {
		return nil, fmt.Errorf("%s is not an image", path)
	}

	frames, err := cached(path+firstFrameKey, func(_ string, side int) ([]Frame, error) { return decode(path, side) })

	if err != nil || len(frames) == 0 {
		return nil, err
	}

	return frames[0].Image, nil
}
