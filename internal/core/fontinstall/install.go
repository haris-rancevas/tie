package fontinstall

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"time"
)

type Font struct {
	Path   string
	SHA256 string
}

const Source = "https://github.com/ryanoasis/nerd-fonts/raw/v3.5.1/patched-fonts/"

var Pinned = []Font{
	{Path: "NerdFontsSymbolsOnly/SymbolsNerdFontMono-Regular.ttf", SHA256: "fe471e538392f51910faab985fa8e192a39dd3426125edd15b71b3680df0e749"},
	{Path: "JetBrainsMono/Ligatures/JetBrainsMonoNerdFontMono-Regular.ttf", SHA256: "f2a5ea6cfab397445ffab00c0370927b66d61e560a05db5db271b42006381c1a"},
}

const (
	fontDirMode     = 0o755
	fontFileMode    = 0o644
	downloadTimeout = 2 * time.Minute
	maxFontBytes    = 16 << 20
)

func (f Font) file() string { return path.Base(f.Path) }

func Install(source, dir string, fonts []Font) error {
	return installWithin(downloadTimeout, source, dir, fonts)
}

func installWithin(timeout time.Duration, source, dir string, fonts []Font) error {
	client := &http.Client{Timeout: timeout}
	downloads := map[Font][]byte{}

	for _, font := range fonts {
		if installed(dir, font) {
			continue
		}

		data, err := download(client, source, font)

		if err != nil {
			return err
		}

		downloads[font] = data
	}

	return write(dir, downloads)
}

func installed(dir string, font Font) bool {
	data, err := os.ReadFile(filepath.Join(dir, font.file()))

	return err == nil && checksum(data) == font.SHA256
}

func checksum(data []byte) string {
	digest := sha256.Sum256(data)

	return hex.EncodeToString(digest[:])
}

func download(client *http.Client, source string, font Font) ([]byte, error) {
	response, err := client.Get(source + font.Path)

	if err != nil {
		return nil, err
	}

	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download %s: %s", font.file(), response.Status)
	}

	data, err := io.ReadAll(io.LimitReader(response.Body, maxFontBytes))

	if err != nil {
		return nil, err
	}

	if checksum(data) != font.SHA256 {
		return nil, fmt.Errorf("download %s: checksum mismatch", font.file())
	}

	return data, nil
}

func write(dir string, downloads map[Font][]byte) error {
	if len(downloads) == 0 {
		return nil
	}

	if err := os.MkdirAll(dir, fontDirMode); err != nil {
		return err
	}

	for font, data := range downloads {
		if err := writeWhole(filepath.Join(dir, font.file()), data); err != nil {
			return err
		}
	}

	return nil
}

func writeWhole(target string, data []byte) error {
	partial := target + ".partial"

	err := os.WriteFile(partial, data, fontFileMode)

	if err == nil {
		err = os.Rename(partial, target)
	}

	if err != nil {
		os.Remove(partial)
	}

	return err
}
