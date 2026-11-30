package preview

import "testing"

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
