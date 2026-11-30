package preview

import (
	"regexp"
	"strings"

	"ide/internal/media"
)

const (
	maxImageRows = 20
	imageIndent  = "  "
)

var (
	imageLine = regexp.MustCompile(`^\s*!\[[^\]]*\]\(<?([^)\s>]+)>?[^)]*\)\s*$`)
	fenceLine = regexp.MustCompile("^\\s*(```|~~~)")
)

type section struct {
	text  string
	image []string
}

type sections struct {
	done []section
	text []string
}

func (s *sections) addImage(lines []string) {
	s.flush()
	s.done = append(s.done, section{image: lines})
}

func (s *sections) flush() {
	if len(s.text) > 0 {
		s.done = append(s.done, section{text: strings.Join(s.text, "\n")})
		s.text = nil
	}
}

func splitImages(source, from string, width int) []section {
	var s sections
	inFence := false
	for _, line := range strings.Split(source, "\n") {
		inFence = inFence != fenceLine.MatchString(line)
		if picture, ok := imageAt(line, from, width); ok && !inFence {
			s.addImage(picture)
			continue
		}
		s.text = append(s.text, line)
	}
	s.flush()
	return s.done
}

func imageAt(line, from string, width int) ([]string, bool) {
	match := imageLine.FindStringSubmatch(line)
	if match == nil || IsExternal(match[1]) {
		return nil, false
	}
	lines, ok := media.RenderFile(ResolvePath(match[1], from), width-len(imageIndent)-wrapMargin, maxImageRows)
	for i := range lines {
		lines[i] = imageIndent + lines[i]
	}
	return append(lines, ""), ok
}

func renderWithImages(source, from string, width int) []string {
	var lines []string
	for _, s := range splitImages(source, from, width) {
		if s.image != nil {
			lines = append(lines, s.image...)
			continue
		}
		lines = append(lines, markdownLines(s.text, width)...)
	}
	return lines
}
