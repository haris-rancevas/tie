package preview

import (
	"net/url"
	"path/filepath"
	"regexp"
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
	if len(word) == 0 {
		return false
	}
	text := string(line)
	for offset := 0; ; {
		i := strings.Index(text[offset:], string(word))
		if i < 0 {
			return false
		}
		start := len([]rune(text[:offset+i]))
		if x >= start && x < start+len(word) {
			return true
		}
		offset += i + len(string(word))
	}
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
