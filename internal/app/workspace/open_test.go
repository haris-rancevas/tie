package workspace

import (
	"os"
	"path/filepath"
	"testing"

	"tie/config"
)

func opensAsText(t *testing.T, w *Workspace, dir, name, content string) bool {
	t.Helper()
	path := filepath.Join(dir, name)
	os.WriteFile(path, []byte(content), 0o644)

	if _, _, err := w.Open(path, false); err != nil {
		t.Fatal(err)
	}

	if e := w.Current(); e == nil || e.Path != path {
		t.Fatalf("%s did not open a tab", name)
	}

	return w.Viewer(w.Current()) == nil
}

func TestTextOpensAsTextWhateverItsName(t *testing.T) {
	dir := t.TempDir()
	m := New(dir, config.Default(), func() string { return "" })
	t.Cleanup(m.Assist.Close)

	for _, name := range []string{"notes.md", "Makefile", "notes", "data.xyz", ".envrc"} {
		if !opensAsText(t, m, dir, name, "plain words\n") {
			t.Errorf("%s holds text and should open as text", name)
		}
	}

	for _, name := range []string{".DS_Store", "app.test"} {
		if opensAsText(t, m, dir, name, "Bud1\x00\x00binary") {
			t.Errorf("%s holds binary data and should say its format is not supported", name)
		}
	}
}
