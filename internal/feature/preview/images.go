package preview

import (
	"fmt"
	"os"
	"strings"

	"tie/internal/feature/preview/internal/links"

	"tie/internal/ui/media"
)

const maxImageRows = 20

func drawImage(from string) func(target string, width int) ([]string, bool) {
	return func(target string, width int) ([]string, bool) {
		if links.External(target) {
			return nil, false
		}

		return media.RenderFile(links.Resolve(target, from), width, maxImageRows)
	}
}

func releaseImages(targets []string, from string) {
	for _, target := range targets {
		media.Forget(links.Resolve(target, from), media.DefaultRenderer())
	}
}

func imageStamp(targets []string, from string) string {
	var stamp strings.Builder

	for _, target := range targets {
		if info, err := os.Stat(links.Resolve(target, from)); err == nil {
			fmt.Fprintf(&stamp, "%s %d %d\n", target, info.ModTime().UnixNano(), info.Size())
		}
	}

	return stamp.String()
}
