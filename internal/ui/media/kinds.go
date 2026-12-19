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
	// Converted images are turned into PNG by macOS first.
	Converted
	Video
	Audio
)

var kinds = map[string]Kind{
	".png": Still, ".jpg": Still, ".jpeg": Still, ".webp": Still, ".bmp": Still, ".tif": Still, ".tiff": Still,
	".gif":  Animation,
	".svg":  Vector,
	".heic": Converted, ".heif": Converted, ".avif": Converted, ".jxl": Converted, ".jp2": Converted,
	".ico": Converted, ".icns": Converted, ".cur": Converted, ".psd": Converted, ".tga": Converted,
	".exr": Converted, ".dds": Converted, ".sgi": Converted, ".pict": Converted, ".ktx": Converted, ".ktx2": Converted, ".astc": Converted,
	".dng": Converted, ".cr2": Converted, ".cr3": Converted, ".crw": Converted, ".nef": Converted, ".nrw": Converted, ".arw": Converted,
	".srf": Converted, ".sr2": Converted, ".raf": Converted, ".orf": Converted, ".rw2": Converted, ".pef": Converted, ".srw": Converted,
	".erf": Converted, ".dcr": Converted, ".mrw": Converted, ".3fr": Converted, ".iiq": Converted, ".mos": Converted, ".raw": Converted,
	".mp4": Video, ".mov": Video, ".webm": Video, ".mkv": Video, ".avi": Video, ".m4v": Video,
	".mp3": Audio, ".wav": Audio, ".m4a": Audio, ".aac": Audio, ".flac": Audio, ".ogg": Audio, ".opus": Audio, ".aiff": Audio, ".aif": Audio,
}

func KindOf(path string) Kind { return kinds[strings.ToLower(filepath.Ext(path))] }

func IsMedia(path string) bool { return KindOf(path) != NotMedia }

// PlaysElsewhere is true for files tie can only hand to another app to play.
func PlaysElsewhere(path string) bool {
	kind := KindOf(path)

	return kind == Video || kind == Audio
}
