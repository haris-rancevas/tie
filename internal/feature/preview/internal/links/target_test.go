package links

import "testing"

func TestTargetsResolveToFilesOrStayExternal(t *testing.T) {
	if !External("https://go.dev") || !External("mailto:a@b.c") || External("./guide.md") || External("/abs/x.md") {
		t.Fatal("only links with a scheme are external")
	}

	if got := Resolve("../guide.md#intro", "/repo/docs/readme.md"); got != "/repo/guide.md" {
		t.Fatalf("resolved %q", got)
	}
}
