package app

import (
	"regexp"
	"strings"

	"github.com/charmbracelet/glamour"
	glamouransi "github.com/charmbracelet/glamour/ansi"
	"github.com/charmbracelet/glamour/styles"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"ide/internal/theme"
)

const (
	popupW     = 72
	popupLines = 16
)

var popupBox = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(theme.Accent).Padding(0, 1)

func (m *Model) renderPopup(md string) string {
	lines := strings.Split(m.markdown(md), "\n")
	return popupBox.Render(strings.Join(fitPopup(lines), "\n"))
}

var markdownLink = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)

func (m *Model) markdown(md string) string {
	md = markdownLink.ReplaceAllString(md, "$1")
	renderer, err := m.markdownRenderer()
	if err != nil {
		return md
	}
	rendered, err := renderer.Render(md)
	if err != nil {
		return md
	}
	return strings.Trim(rendered, "\n")
}

func (m *Model) markdownRenderer() (*glamour.TermRenderer, error) {
	if m.md != nil {
		return m.md, nil
	}
	var err error
	m.md, err = glamour.NewTermRenderer(glamour.WithStyles(compactMarkdownStyle()), glamour.WithWordWrap(popupW-6), glamour.WithColorProfile(lipgloss.ColorProfile()))
	return m.md, err
}

func fitPopup(lines []string) []string {
	lines = trimBlankEdges(lines)
	if len(lines) > popupLines {
		lines = append(lines[:popupLines-1], theme.Gutter.Render("…"))
	}
	fitted := make([]string, len(lines))
	for i, l := range lines {
		fitted[i] = ansi.Truncate(trimTrailingSpace(l), popupW-4, "…")
	}
	return fitted
}

func (m *Model) placePopup(base string) string {
	above, below := m.hover.y-menuBarHeight, m.h-2-m.hover.y
	opensUp := lipgloss.Height(m.hover.popup) > below && above > below
	room := below
	if opensUp {
		room = above
	}
	box := clipBox(m.hover.popup, room)
	y := m.hover.y + 1
	if opensUp {
		y = m.hover.y - lipgloss.Height(box)
	}
	x := max(0, min(m.hover.x, m.w-lipgloss.Width(box)))
	return overlay(base, box, x, y)
}

func clipBox(box string, height int) string {
	lines := strings.Split(box, "\n")
	if len(lines) <= height || height < 2 {
		return box
	}
	return strings.Join(append(lines[:height-1], lines[len(lines)-1]), "\n")
}

func overlay(base, box string, x, y int) string {
	lines := strings.Split(base, "\n")
	for i, bl := range strings.Split(box, "\n") {
		row := y + i
		if row < 0 || row >= len(lines) {
			continue
		}
		line := lines[row]
		left := ansi.Truncate(line, x, "")
		if pad := x - ansi.StringWidth(left); pad > 0 {
			left += strings.Repeat(" ", pad)
		}
		right := ansi.TruncateLeft(line, x+ansi.StringWidth(bl), "")
		lines[row] = left + bl + right
	}
	return strings.Join(lines, "\n")
}

func compactMarkdownStyle() glamouransi.StyleConfig {
	style := styles.DarkStyleConfig
	noMargin := uint(0)
	style.Document.BlockPrefix, style.Document.BlockSuffix, style.Document.Margin = "", "", &noMargin
	style.CodeBlock.Margin = &noMargin
	style.HorizontalRule.Format = ""
	for _, heading := range []*glamouransi.StyleBlock{&style.H2, &style.H3, &style.H4, &style.H5, &style.H6} {
		heading.Prefix = ""
	}
	return style
}

func isBlank(line string) bool { return strings.TrimSpace(ansi.Strip(line)) == "" }

func trimBlankEdges(lines []string) []string {
	for len(lines) > 0 && isBlank(lines[0]) {
		lines = lines[1:]
	}
	for len(lines) > 0 && isBlank(lines[len(lines)-1]) {
		lines = lines[:len(lines)-1]
	}
	return lines
}

func trimTrailingSpace(line string) string {
	visible := ansi.StringWidth(strings.TrimRight(ansi.Strip(line), " "))
	return ansi.Truncate(line, visible, "")
}
