package links

import (
	"net/url"
	"path/filepath"
	"strings"
)

func External(target string) bool {
	parsed, err := url.Parse(target)

	return err == nil && parsed.Scheme != "" && parsed.Scheme != "file"
}

func Resolve(target, from string) string {
	target, _, _ = strings.Cut(target, "#")
	target = strings.TrimPrefix(target, "file://")

	if filepath.IsAbs(target) {
		return target
	}

	return filepath.Join(filepath.Dir(from), target)
}
