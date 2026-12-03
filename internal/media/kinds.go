package media

import (
	"path/filepath"
	"strings"
)

type Kind int

const (
	NotMedia Kind = iota
	Still
	Animation
	Vector
)

var kinds = map[string]Kind{
	".png": Still, ".jpg": Still, ".jpeg": Still, ".webp": Still, ".bmp": Still, ".tif": Still, ".tiff": Still,
	".gif": Animation,
	".svg": Vector,
}

func KindOf(path string) Kind { return kinds[strings.ToLower(filepath.Ext(path))] }

func IsMedia(path string) bool { return KindOf(path) != NotMedia }
