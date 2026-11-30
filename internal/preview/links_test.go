package preview

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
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
	images := 0
	for _, part := range parts {
		if part.image != nil {
			images++
		}
	}
	if images != 1 || len(parts) != 3 {
		t.Fatalf("expected text, one image, text; got %d parts with %d images", len(parts), images)
	}
	if !strings.Contains(parts[2].text, "inside a fence") {
		t.Fatal("images inside code fences stay as code")
	}
	if _, ok := imageAt("![remote](https://example.com/x.png)", filepath.Join(dir, "README.md"), 60); ok {
		t.Fatal("remote images are not fetched")
	}
}
