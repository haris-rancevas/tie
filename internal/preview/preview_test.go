package preview

import (
	"image"
	"image/png"
	"os"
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

func paneFor(t *testing.T, name, source string, width int) (*Pane, *editor.Model) {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	e := editor.New(path, source, config.Default().ResolvedSettings(), nil)
	pane := &Pane{}
	pane.render(e, width)
	return pane, e
}

func plainLines(p *Pane) []string {
	out := make([]string, len(p.lines))
	for i, l := range p.lines {
		out[i] = ansi.Strip(l)
	}
	return out
}

func find(t *testing.T, p *Pane, word string) (x, y int) {
	t.Helper()
	for row, line := range plainLines(p) {
		if at := strings.Index(line, word); at >= 0 {
			return lipgloss.Width(line[:at]), row
		}
	}
	t.Fatalf("no %q in\n%s", word, strings.Join(plainLines(p), "\n"))
	return 0, 0
}

func writePNG(t *testing.T, path string, height int) {
	t.Helper()
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if err := png.Encode(file, image.NewRGBA(image.Rect(0, 0, 40, height))); err != nil {
		t.Fatal(err)
	}
}

func TestClickingLinkTextFindsItsTarget(t *testing.T) {
	pane, _ := paneFor(t, "README.md", "See [the guide](./docs/guide.md#setup) for more.\n", 60)
	x, y := find(t, pane, "the guide")
	if got := pane.LinkAt(x+2, y); got != "./docs/guide.md#setup" {
		t.Fatalf("link at the text gave %q", got)
	}
	if got := pane.LinkAt(x-3, y); got != "" {
		t.Fatalf("plain text gave %q", got)
	}
}

func TestCopyButtonsCopyTheirCodeBlock(t *testing.T) {
	pane, _ := paneFor(t, "README.md", "Intro.\n\n```sh\nmake install\n```\n\nMiddle.\n\n```go\nfmt.Println(1)\n```\n", 50)
	var copied []string
	for y, line := range plainLines(pane) {
		if at := strings.Index(line, icons.UI().Copy); at >= 0 {
			code, ok := pane.CodeAt(lipgloss.Width(line[:at]), y)
			if !ok {
				t.Fatalf("copy button on row %d does nothing", y)
			}
			copied = append(copied, code)
		}
	}
	if len(copied) != 2 || copied[0] != "make install" || copied[1] != "fmt.Println(1)" {
		t.Fatalf("copied %q", copied)
	}
	if _, ok := pane.CodeAt(0, 0); ok {
		t.Fatal("only the copy button copies")
	}
}

func TestDraggingSelectsRenderedText(t *testing.T) {
	pane, e := paneFor(t, "notes.md", "First line here.\n\nSecond line there.\n", 60)
	fromX, fromY := find(t, pane, "line here")
	toX, toY := find(t, pane, "there")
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

func TestJSONRendersAsPrettyUnboxedCode(t *testing.T) {
	pane, _ := paneFor(t, "theme.json", `{"background": "", "accent": "#4fa3ff"}`, 60)
	text := strings.Join(plainLines(pane), "\n")
	if strings.Contains(text, "╭") || !strings.Contains(text, `  "accent": "#4fa3ff"`) {
		t.Fatalf("json should render pretty and unboxed:\n%s", text)
	}
}

func TestLocalImagesAreDrawnAndRedrawnWhenTheyChange(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, filepath.Join(dir, "shot.png"), 20)
	path := filepath.Join(dir, "README.md")
	e := editor.New(path, "![shot](shot.png)\n\n![remote](https://example.com/x.png)\n", config.Default().ResolvedSettings(), nil)
	var pane Pane
	pane.render(e, 60)
	before := len(pane.lines)
	if before < 3 || !strings.Contains(strings.Join(plainLines(&pane), "\n"), "remote") {
		t.Fatalf("want the local image drawn and the remote one as a label:\n%s", strings.Join(plainLines(&pane), "\n"))
	}
	writePNG(t, filepath.Join(dir, "shot.png"), 60)
	pane.render(e, 60)
	if len(pane.lines) == before {
		t.Fatal("a changed image should be redrawn without editing the Markdown")
	}
}

func TestTargetsResolveToFilesOrStayExternal(t *testing.T) {
	if !IsExternal("https://go.dev") || !IsExternal("mailto:a@b.c") || IsExternal("./guide.md") || IsExternal("/abs/x.md") {
		t.Fatal("only links with a scheme are external")
	}
	if got := ResolvePath("../guide.md#intro", "/repo/docs/readme.md"); got != "/repo/guide.md" {
		t.Fatalf("resolved %q", got)
	}
}
