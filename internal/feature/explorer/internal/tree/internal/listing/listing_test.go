package listing

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestDirectoryOrderAndDotfiles(t *testing.T) {
	dir := t.TempDir()
	for _, folder := range []string{"src", ".git"} {
		if err := os.Mkdir(filepath.Join(dir, folder), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, file := range []string{"b.go", "a.md", ".env"} {
		if err := os.WriteFile(filepath.Join(dir, file), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	ignored := map[string]bool{filepath.Join(dir, ".env"): true, filepath.Join(dir, "b.go"): true}

	for _, tc := range []struct {
		name    string
		hidden  bool
		ignored map[string]bool
		want    []string
	}{
		{"hide dotfiles", false, nil, []string{"src", "a.md", "b.go"}},
		{"show dotfiles", true, nil, []string{".git", "src", ".env", "a.md", "b.go"}},
		{"show ignored dotfiles", true, ignored, []string{".git", "src", ".env", "a.md"}},
		{"hide ignored dotfiles", false, ignored, []string{"src", "a.md"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var got []string
			for _, n := range (Options{ShowHidden: tc.hidden, Ignored: tc.ignored}).Read(dir) {
				got = append(got, filepath.Base(n.Path))
			}
			if !slices.Equal(got, tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}
