package preview

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"tie/config"
	"tie/internal/editor"
)

func TestLinksAreFoundInMarkdown(t *testing.T) {
	links := findLinks("See [the guide](./docs/guide.md#setup) and <https://go.dev> or https://example.com/x.")
	want := []string{"./docs/guide.md#setup", "https://go.dev", "https://example.com/x."}
	if len(links) < 2 || links[0].target != want[0] || links[1].target != want[1] {
		t.Fatalf("links %+v", links)
	}
}

func TestClickingTheLinkTextOrItsTargetFindsTheLink(t *testing.T) {
	links := []link{{"the guide", "./docs/guide.md"}}
	line := "  See the guide /docs/guide.md for more"
	for _, x := range []int{8, 18} {
		if got := linkAt(line, x, links); got != "./docs/guide.md" {
			t.Errorf("x=%d found %q", x, got)
		}
	}
	if got := linkAt(line, 3, links); got != "" {
		t.Errorf("plain text should not be a link, got %q", got)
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

func TestImagesOnTheirOwnLineRenderInline(t *testing.T) {
	dir := t.TempDir()
	img := image.NewRGBA(image.Rect(0, 0, 40, 20))
	file, _ := os.Create(filepath.Join(dir, "shot.png"))
	png.Encode(file, img)
	file.Close()
	source := "# Title\n\n![a screenshot](./shot.png)\n\nText after.\n\n```md\n![inside a fence](./shot.png)\n```\n"
	parts := splitImages(source, filepath.Join(dir, "README.md"), 60)
	images, fencedAsCode := 0, false
	for _, part := range parts {
		boxed := ansi.Strip(strings.Join(part.image, "\n"))
		switch {
		case strings.Contains(boxed, "inside a fence"):
			fencedAsCode = true
		case part.image != nil:
			images++
		}
	}
	if images != 1 || !fencedAsCode {
		t.Fatalf("want one image and the fenced one shown as code; got %d images, fenced as code %v", images, fencedAsCode)
	}
	if _, ok := imageAt("![remote](https://example.com/x.png)", filepath.Join(dir, "README.md"), 60); ok {
		t.Fatal("remote images are not fetched")
	}
}

func TestHTMLImagesRenderAndPicturesShowTheirDarkVariant(t *testing.T) {
	dir := t.TempDir()
	for name, height := range map[string]int{"dark.png": 10, "light.png": 60, "shot.png": 20} {
		file, _ := os.Create(filepath.Join(dir, name))
		png.Encode(file, image.NewRGBA(image.Rect(0, 0, 40, height)))
		file.Close()
	}
	source := `<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="dark.png">
    <img src="light.png" alt="logo" height="80">
  </picture>
</p>
<img src="shot.png" alt="shot">
<a href="x"><img src="https://img.shields.io/badge/x-y-blue"></a>`
	from := filepath.Join(dir, "README.md")
	var images [][]string
	for _, part := range splitImages(source, from, 60) {
		if part.image != nil {
			images = append(images, part.image)
		}
	}
	dark, _ := imageAt("![d](dark.png)", from, 60)
	drawn := func(lines []string) int {
		count := 0
		for _, line := range lines {
			if strings.TrimSpace(line) != "" {
				count++
			}
		}
		return count
	}
	if len(images) != 2 || drawn(images[0]) != drawn(dark) {
		t.Fatalf("want the dark logo and the local shot, got %d images (first %d lines, dark is %d)", len(images), len(images[0]), len(dark))
	}
	for _, part := range splitImages(source, from, 60) {
		if strings.Contains(part.text, "light.png") {
			t.Fatalf("the skipped fallback must not show as text: %q", part.text)
		}
	}
}

func TestPreviewRedrawsWhenAnImageItShowsChanges(t *testing.T) {
	dir := t.TempDir()
	write := func(height int) {
		file, _ := os.Create(filepath.Join(dir, "shot.png"))
		png.Encode(file, image.NewRGBA(image.Rect(0, 0, 40, height)))
		file.Close()
	}
	write(20)
	path := filepath.Join(dir, "README.md")
	os.WriteFile(path, []byte("![shot](shot.png)\n"), 0o644)
	e := editor.New(path, "![shot](shot.png)\n", config.Default().ResolvedSettings(), nil)
	var pane Pane
	pane.render(e, 60)
	before := len(pane.lines)
	write(60)
	pane.render(e, 60)
	if len(pane.lines) == before {
		t.Fatal("a changed image should be redrawn without editing the Markdown")
	}
}
