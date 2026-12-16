package decode

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// Converted decodes formats Go cannot read by having macOS write them as PNG.
func Converted(path string, side int) ([]Frame, error) {
	dir, err := os.MkdirTemp("", "tie-image-")

	if err != nil {
		return nil, err
	}

	defer os.RemoveAll(dir)
	png := filepath.Join(dir, "image.png")

	if out, err := exec.Command("sips", "-s", "format", "png", path, "--out", png).CombinedOutput(); err != nil {
		return nil, fmt.Errorf("could not convert %s: %v %s", filepath.Base(path), err, out)
	}

	return Still(png, side)
}
