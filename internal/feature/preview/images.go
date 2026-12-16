package preview

import (
	"fmt"
	"net/url"
	"os"
	"strings"

	"tie/internal/feature/preview/internal/links"
	"tie/internal/ui/icons"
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

const gitHubHost = "github.com"

func linkKind(target, from string) string {
	switch {
	case links.External(target):
		return icons.DestinationIcon(icons.ExternalPage)
	case strings.HasPrefix(target, "#"):
		return icons.DestinationIcon(icons.SamePage)
	}

	if info, err := os.Stat(links.Resolve(target, from)); err == nil && info.IsDir() {
		return icons.DestinationIcon(icons.Folder)
	}

	return icons.DestinationIcon(icons.File)
}

func linkIcon(from string) func(target string) string {
	return func(target string) string {
		if links.External(target) {
			if parsed, err := url.Parse(target); err == nil && strings.TrimPrefix(parsed.Host, "www.") == gitHubHost {
				return icons.UI().GitHubLink
			}

			return ""
		}

		if strings.HasPrefix(target, "#") {
			return ""
		}

		info, err := os.Stat(links.Resolve(target, from))

		switch {
		case err != nil:
			return ""
		case info.IsDir():
			return icons.UI().FolderLink
		}

		return icons.UI().FileLink
	}
}
