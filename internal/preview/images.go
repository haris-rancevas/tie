package preview

import (
	"fmt"
	"os"
	"regexp"
	"strings"

	"tie/internal/media"
)

const (
	maxImageRows = 20
	imageIndent  = "  "
)

var (
	imageLine  = regexp.MustCompile(`^\s*!\[[^\]]*\]\(<?([^)\s>]+)>?[^)]*\)\s*$`)
	htmlImage  = regexp.MustCompile(`^\s*(?:<a\b[^>]*>\s*)?<img\b[^>]*\bsrc="([^"]+)"[^>]*>\s*(?:</a>)?\s*$`)
	darkSource = regexp.MustCompile(`<source\b[^>]*prefers-color-scheme:\s*dark[^>]*\bsrcset="([^"]+)"`)
	fenceLine  = regexp.MustCompile("^\\s*(```|~~~)")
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
	inFence, inPicture, pictureShown := false, false, false
	lines := strings.Split(source, "\n")
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		if !inFence && alertStart.MatchString(line) {
			end := i + 1
			for end < len(lines) && quoteLine.MatchString(lines[end]) {
				end++
			}
			s.addImage(alertBlock(lines[i:end], width))
			i = end - 1
			continue
		}
		if !inFence && fenceLine.MatchString(line) {
			end := i + 1
			for end < len(lines) && !fenceLine.MatchString(lines[end]) {
				end++
			}
			s.addImage(codeBox(strings.Join(lines[i:min(end+1, len(lines))], "\n"), width))
			i = end
			continue
		}
		inFence = inFence != fenceLine.MatchString(line)
		if !inFence && (centeredStart.MatchString(line) || tableStart.MatchString(line)) {
			end := i
			for end < len(lines)-1 && !strings.Contains(strings.ToLower(lines[end]), blockEnd(line)) {
				end++
			}
			s.addImage(layoutBlock(strings.Join(lines[i:end+1], "\n"), from, width))
			i = end
			continue
		}
		if strings.Contains(line, "<picture") {
			inPicture, pictureShown = true, false
		}
		if inPicture && pictureShown && htmlImage.MatchString(line) {
			continue
		}
		if target, found := imageTarget(line, inPicture); found && !inFence {
			if picture, ok := imageFile(target, from, width); ok {
				s.addImage(picture)
				pictureShown = inPicture
				continue
			}
		}
		inPicture = inPicture && !strings.Contains(line, "</picture>")
		s.text = append(s.text, line)
	}
	s.flush()
	return s.done
}

// The preview is dark, so a <picture> shows its dark-scheme <source> and skips the fallback <img>.
func imageTarget(line string, inPicture bool) (string, bool) {
	if match := imageLine.FindStringSubmatch(line); match != nil {
		return match[1], true
	}
	if match := darkSource.FindStringSubmatch(line); match != nil && inPicture {
		return match[1], true
	}
	if match := htmlImage.FindStringSubmatch(line); match != nil {
		return match[1], true
	}
	return "", false
}

func imageAt(line, from string, width int) ([]string, bool) {
	match := imageLine.FindStringSubmatch(line)
	if match == nil {
		return nil, false
	}
	return imageFile(match[1], from, width)
}

func imageFile(target, from string, width int) ([]string, bool) {
	if IsExternal(target) {
		return nil, false
	}
	lines, ok := media.RenderFile(ResolvePath(target, from), width-len(imageIndent)-wrapMargin, maxImageRows)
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

func imageStamp(source, from string) string {
	var stamp strings.Builder
	for _, line := range strings.Split(source, "\n") {
		target, found := imageTarget(line, true)
		if !found || IsExternal(target) {
			continue
		}
		if info, err := os.Stat(ResolvePath(target, from)); err == nil {
			fmt.Fprintf(&stamp, "%s %d %d\n", target, info.ModTime().UnixNano(), info.Size())
		}
	}
	return stamp.String()
}
