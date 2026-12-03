package preview

import (
	"html"
	"regexp"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"tie/internal/icons"
	"tie/internal/theme"
)

const (
	cellPadding   = 1
	unwrappedCode = 1000
)

var (
	markdownLink  = regexp.MustCompile(`(!?)\[([^\]]*)\]\([^)]*\)`)
	centeredStart = regexp.MustCompile(`(?i)^\s*<p\b[^>]*\balign="center"`)
	tableStart    = regexp.MustCompile(`(?i)^\s*<table\b`)
	tableRow      = regexp.MustCompile(`(?is)<tr\b[^>]*>(.*?)</tr>`)
	tableCell     = regexp.MustCompile(`(?is)<t[dh]\b[^>]*>(.*?)</t[dh]>`)
	anyTag        = regexp.MustCompile(`<(/?)([a-zA-Z][a-zA-Z0-9]*)\b[^>]*>`)
	htmlImageTag  = regexp.MustCompile(`(?i)<img\b[^>]*\bsrc="([^"]+)"[^>]*>`)
	alertStart    = regexp.MustCompile(`(?i)^\s*>\s*\[!(note|tip|important|warning|caution)\]\s*$`)
	quoteLine     = regexp.MustCompile(`^\s*>`)
	htmlLink      = regexp.MustCompile(`(?is)<a\b[^>]*\bhref="([^"]*)"[^>]*>(.*?)</a>`)
)

var htmlToMarkdownRules = []struct {
	pattern *regexp.Regexp
	with    string
}{
	{regexp.MustCompile(`(?is)<h([1-6])\b[^>]*>(.*?)</h[1-6]>`), "\n\n### $2\n\n"},
	{regexp.MustCompile(`(?is)<p\b[^>]*>(.*?)</p>`), "\n\n$1\n\n"},
	{regexp.MustCompile(`(?i)<br\s*/?>`), "  \n"},
	{regexp.MustCompile(`(?is)<kbd>(.*?)</kbd>`), "`$1`"},
	{regexp.MustCompile(`(?is)<(?:b|strong)>(.*?)</(?:b|strong)>`), "**$1**"},
	{regexp.MustCompile(`(?is)<(?:i|em)>(.*?)</(?:i|em)>`), "*$1*"},
}

var sectionHeading = regexp.MustCompile(`^#{1,2}\s`)

// GitHub draws a line under # and ## headings; a thematic break after them gives the same in Glamour.
func underlineSections(source string) string {
	lines := strings.Split(source, "\n")
	out := make([]string, 0, len(lines))
	inFence := false
	for _, line := range lines {
		inFence = inFence != fenceLine.MatchString(line)
		out = append(out, line)
		if !inFence && sectionHeading.MatchString(line) {
			out = append(out, "", "---", "")
		}
	}
	return strings.Join(out, "\n")
}

// Glamour prints a link's text and then its address; an anchor-only address is left out,
// and clicks find links by their text, so the real addresses stay in findLinks.
func hideLinkTargets(source string) string {
	lines := strings.Split(source, "\n")
	inFence := false
	for i, line := range lines {
		inFence = inFence != fenceLine.MatchString(line)
		if inFence || fenceLine.MatchString(line) {
			continue
		}
		lines[i] = markdownLink.ReplaceAllStringFunc(line, func(link string) string {
			parts := markdownLink.FindStringSubmatch(link)
			if parts[1] == "!" {
				return link
			}
			return "[" + parts[2] + "](#)"
		})
	}
	return strings.Join(lines, "\n")
}

func htmlToMarkdown(fragment string) string {
	fragment = htmlImageTag.ReplaceAllStringFunc(fragment, func(tag string) string {
		if IsExternal(htmlImageTag.FindStringSubmatch(tag)[1]) {
			return tag
		}
		return "\n\n" + tag + "\n\n"
	})
	fragment = htmlLink.ReplaceAllStringFunc(fragment, func(tag string) string {
		parts := htmlLink.FindStringSubmatch(tag)
		if strings.TrimSpace(anyTag.ReplaceAllString(parts[2], "")) == "" {
			return parts[2]
		}
		return "[" + parts[2] + "](" + parts[1] + ")"
	})
	for _, rule := range htmlToMarkdownRules {
		fragment = rule.pattern.ReplaceAllString(fragment, rule.with)
	}
	fragment = anyTag.ReplaceAllStringFunc(fragment, func(tag string) string {
		switch strings.ToLower(anyTag.FindStringSubmatch(tag)[2]) {
		case "img", "picture", "source":
			return tag
		}
		return ""
	})
	return html.UnescapeString(fragment)
}

func blockEnd(start string) string {
	if tableStart.MatchString(start) {
		return "</table>"
	}
	return "</p>"
}

func layoutBlock(block, from string, width int) []string {
	if tableStart.MatchString(block) {
		return htmlTable(block, from, width)
	}
	return centered(renderWithImages(htmlToMarkdown(block), from, width), width)
}

func centered(lines []string, width int) []string {
	out := make([]string, len(lines))
	for i, line := range lines {
		text := ansi.Strip(line)
		left := len(text) - len(strings.TrimLeft(text, " "))
		used := lipgloss.Width(strings.TrimRight(text, " ")) - left
		if used <= 0 {
			continue
		}
		out[i] = strings.Repeat(" ", max(0, (width-used)/2)) + ansi.Cut(line, left, left+used)
	}
	return out
}

func border(left, fill, middle, right string, cells, cellWidth int) string {
	parts := make([]string, cells)
	for i := range parts {
		parts[i] = strings.Repeat(fill, cellWidth+2*cellPadding)
	}
	return borderStyle().Render(left + strings.Join(parts, middle) + right)
}

func borderStyle() lipgloss.Style { return lipgloss.NewStyle().Foreground(theme.Muted) }

func htmlTable(block, from string, width int) []string {
	var rows [][]string
	for _, row := range tableRow.FindAllStringSubmatch(block, -1) {
		var cells []string
		for _, cell := range tableCell.FindAllStringSubmatch(row[1], -1) {
			cells = append(cells, cell[1])
		}
		if len(cells) > 0 {
			rows = append(rows, cells)
		}
	}
	if len(rows) == 0 {
		return nil
	}
	columns := len(rows[0])
	cellWidth := (width - (columns + 1) - 2*cellPadding*columns) / columns
	bar, pad := borderStyle().Render("│"), strings.Repeat(" ", cellPadding)
	out := []string{border("╭", "─", "┬", "╮", columns, cellWidth)}
	for r, cells := range rows {
		rendered := make([][]string, columns)
		tallest := 0
		for i := range columns {
			if i < len(cells) {
				rendered[i] = trimIndent(renderWithImages(htmlToMarkdown(cells[i]), from, cellWidth+2*glamourMargin))
			}
			tallest = max(tallest, len(rendered[i]))
		}
		for line := range tallest {
			var text strings.Builder
			text.WriteString(bar)
			for _, cell := range rendered {
				part := ""
				if line < len(cell) {
					part = ansi.Truncate(cell[line], cellWidth, "")
				}
				for _, s := range []string{pad, part, strings.Repeat(" ", max(0, cellWidth-lipgloss.Width(part))), pad, bar} {
					text.WriteString(s)
				}
			}
			out = append(out, text.String())
		}
		if r < len(rows)-1 {
			out = append(out, border("├", "─", "┼", "┤", columns, cellWidth))
		}
	}
	return append(out, border("╰", "─", "┴", "╯", columns, cellWidth), "")
}

func codeBlocks(source string) []string {
	var blocks, current []string
	inFence := false
	for _, line := range strings.Split(source, "\n") {
		if fenceLine.MatchString(line) {
			if inFence {
				blocks = append(blocks, strings.Join(current, "\n"))
				current = nil
			}
			inFence = !inFence
			continue
		}
		if inFence {
			current = append(current, line)
		}
	}
	return blocks
}

func codeBox(fenced string, width int) []string {
	boxWidth := max(8, width-2*glamourMargin)
	inner := boxWidth - 2 - 2*cellPadding
	var code []string
	for _, line := range trimIndent(markdownLines(fenced, unwrappedCode)) {
		line = ansi.Cut(line, 0, lipgloss.Width(strings.TrimRight(ansi.Strip(line), " ")))
		code = append(code, strings.Split(ansi.Hardwrap(line, inner, true), "\n")...)
	}
	code = trimIndent(code)
	margin, bar, pad := strings.Repeat(" ", glamourMargin), borderStyle().Render("│"), strings.Repeat(" ", cellPadding)
	copyButton := " " + icons.UI().Copy + " "
	out := []string{margin + borderStyle().Render("╭"+strings.Repeat("─", boxWidth-2-lipgloss.Width(copyButton))) + copyButton + borderStyle().Render("╮")}
	for _, line := range code {
		out = append(out, margin+bar+pad+line+strings.Repeat(" ", max(0, inner-lipgloss.Width(line)))+pad+bar)
	}
	return append(out, margin+borderStyle().Render("╰"+strings.Repeat("─", boxWidth-2)+"╯"), "")
}

func trimIndent(lines []string) []string {
	for len(lines) > 0 && strings.TrimSpace(ansi.Strip(lines[0])) == "" {
		lines = lines[1:]
	}
	for len(lines) > 0 && strings.TrimSpace(ansi.Strip(lines[len(lines)-1])) == "" {
		lines = lines[:len(lines)-1]
	}
	indent := -1
	for _, line := range lines {
		text := ansi.Strip(line)
		if strings.TrimSpace(text) != "" {
			lead := len(text) - len(strings.TrimLeft(text, " "))
			if indent < 0 || lead < indent {
				indent = lead
			}
		}
	}
	out := make([]string, len(lines))
	for i, line := range lines {
		out[i] = ansi.Cut(line, max(0, indent), lipgloss.Width(line))
	}
	return out
}

var alertColors = map[string]string{"note": "#4493f8", "tip": "#3fb950", "important": "#ab7df8", "warning": "#d29922", "caution": "#f85149"}

func alertBlock(lines []string, width int) []string {
	kind := strings.ToLower(alertStart.FindStringSubmatch(lines[0])[1])
	var body []string
	for _, line := range lines[1:] {
		body = append(body, strings.TrimPrefix(quoteLine.ReplaceAllString(line, ""), " "))
	}
	color := lipgloss.NewStyle().Foreground(lipgloss.Color(alertColors[kind]))
	margin, bar := strings.Repeat(" ", glamourMargin), color.Render("▎")
	title := strings.ToUpper(kind[:1]) + kind[1:]
	out := []string{margin + bar + " " + color.Bold(true).Render(icons.UI().Alerts[kind]+" "+title)}
	for _, line := range trimIndent(markdownLines(strings.Join(body, "\n"), width-2)) {
		out = append(out, margin+bar+" "+line)
	}
	return append(out, "")
}
