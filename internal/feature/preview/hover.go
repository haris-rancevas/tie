package preview

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"tie/internal/feature/preview/internal/markdown"
	"tie/internal/ui/icons"
	"tie/internal/ui/theme"
)

const (
	linkLabelPadding  = 1
	ellipsis          = "…"
	underlineOn       = "\x1b[4m"
	underlineOff      = "\x1b[24;59m"
	underlineColorRGB = "\x1b[58;2;%d;%d;%dm"
)

var (
	styleChange = regexp.MustCompile(`\x1b\[[0-9;:]*m`)
	leadingIcon = regexp.MustCompile(`^(?:\x{10EEEE}\p{Mn}*| )+`)
)

type pointer struct {
	x, y int
	on   bool
}

func (p *Pane) Point(x, y int) {
	p.pointer = pointer{x, y, true}

	if spot, ok := hotspotAt(p.doc.Copies, p.top+y, x); !ok || spot.Target != p.copied {
		p.copied = ""
	}
}

func (p *Pane) Leave() { p.pointer, p.copied = pointer{}, "" }

// hovered is the link or copy button under the pointer, with the rest of a link that wraps onto the rows beside it.
func (p *Pane) hovered() (spots []markdown.Hotspot, copyButton bool) {
	if !p.pointer.on {
		return nil, false
	}

	row := p.top + p.pointer.y

	if at, ok := hotspotAt(p.doc.Links, row, p.pointer.x); ok {
		return sameLink(p.doc.Links, at), false
	}

	if at, ok := hotspotAt(p.doc.Copies, row, p.pointer.x); ok {
		return []markdown.Hotspot{at}, true
	}

	return nil, false
}

func (p *Pane) drawHover(line string, spot markdown.Hotspot, copyButton bool) string {
	switch {
	case copyButton:
		return underline(hoverCopy(line), spot.From, spot.To, theme.Muted)
	case spot.Plain:
		for _, badge := range p.doc.Faded[spot.Target] {
			line = strings.ReplaceAll(line, badge.From, badge.To)
		}

		return line
	}

	return underline(line, spot.From, spot.To, theme.Accent)
}

// HoveredLink is where the link under the pointer goes, with an icon for what kind of place that is.
func (p *Pane) HoveredLink(from string) (icon, target string) {
	spots, copyButton := p.hovered()

	if len(spots) == 0 || copyButton {
		return "", ""
	}

	return linkKind(spots[0].Target, from), spots[0].Target
}

// An underlined icon is its own image, since an icon cell cannot be underlined. A copy button has its row to itself.
func hoverCopy(line string) string {
	return strings.Replace(line, icons.UI().Copy, icons.UI().CopyHover, 1)
}

// sameLink is the hovered link with the parts it wraps into: the last part on the row above and the first on the row below.
func sameLink(spots []markdown.Hotspot, at markdown.Hotspot) []markdown.Hotspot {
	run := []markdown.Hotspot{at}

	for s, ok := at, true; ok; {
		if s, ok = wrapsFrom(spots, s, -1); ok {
			run = append([]markdown.Hotspot{s}, run...)
		}
	}

	for s, ok := at, true; ok; {
		if s, ok = wrapsFrom(spots, s, 1); ok {
			run = append(run, s)
		}
	}

	return run
}

func wrapsFrom(spots []markdown.Hotspot, at markdown.Hotspot, step int) (markdown.Hotspot, bool) {
	var found markdown.Hotspot
	ok := false

	for _, s := range spots {
		if s.Row != at.Row+step || s.Target != at.Target {
			continue
		}

		if !ok || step < 0 && s.From > found.From || step > 0 && s.From < found.From {
			found, ok = s, true
		}
	}

	return found, ok
}

// Kitty reads an underline colour on an icon cell as its placement, so the icon before a link stays plain.
func underline(line string, from, to int, color lipgloss.Color) string {
	from += ansi.StringWidth(leadingIcon.FindString(ansi.Strip(ansi.Cut(line, from, to))))

	if from >= to {
		return line
	}

	var r, g, b uint8
	fmt.Sscanf(string(color), "#%02x%02x%02x", &r, &g, &b)
	on := underlineOn + fmt.Sprintf(underlineColorRGB, r, g, b)
	marked := styleChange.ReplaceAllString(ansi.Cut(line, from, to), "${0}"+on)

	return ansi.Cut(line, 0, from) + on + marked + underlineOff + ansi.Cut(line, to, ansi.StringWidth(line))
}
