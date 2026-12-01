package preview

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

func plain(lines []string) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = ansi.Strip(l)
	}
	return out
}

func TestLinksShowOnlyTheirText(t *testing.T) {
	text := strings.Join(plain(markdownLines("Videos play when [FFmpeg](https://ffmpeg.org) is installed.\n\n```md\n[kept](https://example.com)\n```\n", 80)), "\n")
	if !strings.Contains(text, "FFmpeg") || strings.Contains(text, "https://ffmpeg.org") {
		t.Fatalf("link should show only its text:\n%s", text)
	}
	if !strings.Contains(text, "[kept](https://example.com)") {
		t.Fatalf("links inside code stay as written:\n%s", text)
	}
}

func TestCenteredBlocksAreCentered(t *testing.T) {
	for _, line := range plain(renderWithImages("<p align=\"center\">Hello</p>\n", "README.md", 40)) {
		if strings.Contains(line, "Hello") {
			if indent := len(line) - len(strings.TrimLeft(line, " ")); indent < 15 || indent > 20 {
				t.Fatalf("Hello should sit near the middle, indent %d: %q", indent, line)
			}
			return
		}
	}
	t.Fatal("no Hello line")
}

func TestHTMLTableCellsSitSideBySide(t *testing.T) {
	source := `<table>
<tr>
<td><h3>Left</h3><p>One <kbd>ctrl</kbd> + <b>two</b></p></td>
<td><h3>Right</h3><p>Three <a href="https://example.com">site</a></p></td>
</tr>
</table>
`
	lines := plain(renderWithImages(source, "README.md", 80))
	text := strings.Join(lines, "\n")
	for _, line := range lines {
		if left, right := strings.Index(line, "Left"), strings.Index(line, "Right"); left >= 0 && right > 35 {
			if strings.Contains(text, "<") || strings.Contains(text, "https://") {
				t.Fatalf("tags and link targets should not show:\n%s", text)
			}
			return
		}
	}
	t.Fatalf("cells should share rows:\n%s", text)
}

func TestHTMLTablesHaveBorders(t *testing.T) {
	source := "<table>\n<tr><td>a</td><td>b</td></tr>\n<tr><td>c</td><td>d</td></tr>\n</table>\n"
	lines := plain(renderWithImages(source, "README.md", 40))
	text := strings.Join(lines, "\n")
	for _, want := range []string{"╭", "┬", "╮", "├", "┼", "┤", "╰", "┴", "╯", "│"} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %q in\n%s", want, text)
		}
	}
	for _, line := range lines {
		if line != "" && lipgloss.Width(line) > 40 {
			t.Fatalf("table wider than the pane: %q", line)
		}
	}
}

func TestSectionHeadingsAreUnderlinedAcrossThePane(t *testing.T) {
	lines := plain(markdownLines("# Title\n\n## Install\n\nText.\n\n### Small\n\n```md\n## not a heading\n```\n", 40))
	rules := 0
	for _, line := range lines {
		if strings.Count(line, "─") >= 30 {
			rules++
		}
	}
	if rules != 2 {
		t.Fatalf("want rules under # and ## only, got %d:\n%s", rules, strings.Join(lines, "\n"))
	}
}
