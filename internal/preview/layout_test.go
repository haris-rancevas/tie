package preview

import (
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"tie/config"
	"tie/internal/editor"
	"tie/internal/icons"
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

func TestCodeBlocksSitInABoxWithACopyButton(t *testing.T) {
	source := "Intro.\n\n```sh\nmake install\n```\n\nMiddle.\n\n```go\nfmt.Println(1)\n```\n"
	path := filepath.Join(t.TempDir(), "README.md")
	e := editor.New(path, source, config.Default().ResolvedSettings(), nil)
	var pane Pane
	pane.render(e, 50)
	lines := plain(pane.lines)
	text := strings.Join(lines, "\n")
	if strings.Count(text, "╭") != 2 || strings.Count(text, "╰") != 2 || !strings.Contains(text, "make install") {
		t.Fatalf("each code block should be boxed:\n%s", text)
	}
	found := 0
	for y, line := range lines {
		x := strings.Index(line, icons.UI().Copy)
		if x < 0 {
			continue
		}
		code, ok := pane.CodeAt(len([]rune(line[:x])), y)
		want := []string{"make install", "fmt.Println(1)"}[found]
		if !ok || strings.TrimSpace(code) != want {
			t.Fatalf("copy button %d gave %q, %v", found, code, ok)
		}
		found++
	}
	if found != 2 {
		t.Fatalf("want two copy buttons, found %d", found)
	}
	if _, ok := pane.CodeAt(0, 0); ok {
		t.Fatal("only the copy button copies")
	}
}

func TestBadgesShowAsLabelsInsteadOfDisappearing(t *testing.T) {
	source := `<a href="LICENSE"><img src="https://img.shields.io/badge/license-GPL--3.0-blue" alt="License"></a> <img src="https://img.shields.io/github/v/release/x/y" alt="Latest release">

- <img src="https://img.shields.io/badge/-555?logo=go" alt="Go"> [gopls](https://example.com)
`
	text := strings.Join(plain(markdownLines(source, 80)), "\n")
	for _, want := range []string{"license", "GPL-3.0", "Latest release", "Go", "gopls"} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q in\n%s", want, text)
		}
	}
	if strings.Contains(text, "<img") || strings.Contains(text, "shields.io") || strings.Contains(text, "⟦") {
		t.Fatalf("badge markup should not show:\n%s", text)
	}
}

func TestDraggingSelectsRenderedText(t *testing.T) {
	path := filepath.Join(t.TempDir(), "notes.md")
	e := editor.New(path, "First line here.\n\nSecond line there.\n", config.Default().ResolvedSettings(), nil)
	var pane Pane
	pane.render(e, 60)
	row := func(word string) (int, int) {
		for y, line := range plain(pane.lines) {
			if x := strings.Index(line, word); x >= 0 {
				return y, x
			}
		}
		t.Fatalf("no %q", word)
		return 0, 0
	}
	fromY, fromX := row("line here")
	toY, toX := row("there")
	press := tea.MouseMsg{X: fromX, Y: fromY, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress}
	drag := tea.MouseMsg{X: toX + len("there"), Y: toY, Button: tea.MouseButtonLeft, Action: tea.MouseActionMotion}
	release := tea.MouseMsg{X: toX + len("there"), Y: toY, Button: tea.MouseButtonLeft, Action: tea.MouseActionRelease}
	for _, msg := range []tea.MouseMsg{press, drag, release} {
		pane.Mouse(msg, e, 60, 20)
	}
	if got := pane.SelectedText(); got != "line here.\n\nSecond line there" {
		t.Fatalf("selected %q", got)
	}
	pane.Mouse(press, e, 60, 20)
	if pane.SelectedText() != "" {
		t.Fatal("a new click clears the selection")
	}
}

func TestJSONRendersAsPlainHighlightedCode(t *testing.T) {
	path := filepath.Join(t.TempDir(), "theme.json")
	e := editor.New(path, `{"background": "", "accent": "#4fa3ff"}`, config.Default().ResolvedSettings(), nil)
	var pane Pane
	pane.render(e, 60)
	text := strings.Join(plain(pane.lines), "\n")
	if strings.Contains(text, "╭") || !strings.Contains(text, `"accent": "#4fa3ff"`) {
		t.Fatalf("json should render unboxed:\n%s", text)
	}
}

func TestCodeBoxHasNoBlankPaddingLines(t *testing.T) {
	lines := plain(codeBox("```go\na := 1\nb := 2\n```", 50))
	for _, line := range lines[1 : len(lines)-2] {
		if strings.TrimSpace(strings.Trim(line, " │")) == "" {
			t.Fatalf("blank line inside the box:\n%s", strings.Join(lines, "\n"))
		}
	}
}

func TestGitHubAlertsRenderAsTitledBlocks(t *testing.T) {
	lines := plain(renderWithImages("Before.\n\n> [!WARNING]\n> Careful **now**.\n\nAfter.\n", "README.md", 60))
	text := strings.Join(lines, "\n")
	if strings.Contains(text, "[!WARNING]") || !strings.Contains(text, "Warning") || !strings.Contains(text, "Careful now") {
		t.Fatalf("alert should show a title and its text:\n%s", text)
	}
	for _, line := range lines {
		if strings.Contains(line, "Careful now") && !strings.Contains(line, "▎") {
			t.Fatalf("alert text should sit beside the alert bar: %q", line)
		}
	}
}

func TestTableCellsHugTheirBorders(t *testing.T) {
	lines := plain(renderWithImages("<table><tr><td><h3>Left</h3><p>one</p></td><td><p>two</p></td></tr></table>\n", "README.md", 60))
	if len(lines) < 2 || !strings.HasPrefix(lines[1], "│ Left") {
		t.Fatalf("first row should start right after the border:\n%s", strings.Join(lines, "\n"))
	}
}
