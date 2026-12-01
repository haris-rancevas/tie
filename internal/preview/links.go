package preview

import (
	"net/url"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

type link struct{ text, target string }

var (
	inlineLink = regexp.MustCompile(`\[([^\]]*)\]\(<?([^)\s>]+)>?[^)]*\)`)
	autoLink   = regexp.MustCompile(`<((?:https?|mailto):[^>\s]+)>`)
	bareLink   = regexp.MustCompile(`(?:^|\s)((?:https?)://[^\s<>)]+)`)
)

func findLinks(source string) []link {
	var links []link
	for _, m := range inlineLink.FindAllStringSubmatch(source, -1) {
		links = append(links, link{m[1], m[2]})
	}
	for _, m := range htmlLink.FindAllStringSubmatch(source, -1) {
		if text := strings.TrimSpace(anyTag.ReplaceAllString(m[2], "")); text != "" {
			links = append(links, link{text, m[1]})
		}
	}
	for _, pattern := range []*regexp.Regexp{autoLink, bareLink} {
		for _, m := range pattern.FindAllStringSubmatch(source, -1) {
			links = append(links, link{m[1], m[1]})
		}
	}
	return links
}

func (l link) shownAs() []string {
	return []string{l.text, l.target, strings.TrimLeft(l.target, ".")}
}

func linkAt(line string, x int, links []link) string {
	plain := []rune(ansi.Strip(line))
	for _, l := range links {
		for _, shown := range l.shownAs() {
			if covers(plain, []rune(shown), x) {
				return l.target
			}
		}
	}
	return ""
}

func covers(line, word []rune, x int) bool {
	for start := max(0, x-len(word)+1); start <= x && start+len(word) <= len(line); start++ {
		if len(word) > 0 && slices.Equal(line[start:start+len(word)], word) {
			return true
		}
	}
	return false
}

func IsExternal(target string) bool {
	parsed, err := url.Parse(target)
	return err == nil && parsed.Scheme != "" && parsed.Scheme != "file"
}

func ResolvePath(target, from string) string {
	target, _, _ = strings.Cut(target, "#")
	target = strings.TrimPrefix(target, "file://")
	if filepath.IsAbs(target) {
		return target
	}
	return filepath.Join(filepath.Dir(from), target)
}
