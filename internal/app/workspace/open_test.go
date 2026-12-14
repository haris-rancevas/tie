package workspace

import (
	"os"
	"path/filepath"
	"testing"

	"tie/config"
)

func opensAsText(t *testing.T, w *Workspace, dir, name string) bool {
	t.Helper()
	path := filepath.Join(dir, name)
	os.WriteFile(path, []byte("plain words\n"), 0o644)

	if _, _, err := w.Open(path, false); err != nil {
		t.Fatal(err)
	}

	if e := w.Current(); e == nil || e.Path != path {
		t.Fatalf("%s did not open a tab", name)
	}

	return w.Viewer(w.Current()) == nil
}

func TestOnlyDeclaredFormatsOpenAsText(t *testing.T) {
	dir := t.TempDir()
	m := New(dir, config.Default(), func() string { return "" })
	t.Cleanup(m.Assist.Close)

	for _, name := range []string{"notes.md", "data.json", "Makefile", "LICENSE", ".gitignore", "go.sum"} {
		if !opensAsText(t, m, dir, name) {
			t.Errorf("%s is a declared format and should open as text", name)
		}
	}

	for _, name := range []string{".DS_Store", "data.xyz", "app.test"} {
		if opensAsText(t, m, dir, name) {
			t.Errorf("%s is not a declared format and should say so", name)
		}
	}
}
