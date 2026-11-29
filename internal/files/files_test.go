package files

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCreateFileAndFolder(t *testing.T) {
	dir := t.TempDir()
	path, err := CreateFile(dir, "pkg/new.go")
	if err != nil || path != filepath.Join(dir, "pkg", "new.go") {
		t.Fatalf("create file: %s %v", path, err)
	}
	if _, err := CreateFile(dir, "pkg/new.go"); err == nil {
		t.Fatal("creating an existing file must fail, not truncate it")
	}
	if _, err := CreateFolder(dir, "a/b"); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(filepath.Join(dir, "a", "b")); err != nil || !info.IsDir() {
		t.Fatal("folder not created")
	}
}

func TestRejectsEmptyNames(t *testing.T) {
	for _, name := range []string{"", "  ", "/"} {
		if _, err := CreateFile(t.TempDir(), name); err == nil {
			t.Errorf("name %q accepted", name)
		}
	}
}

func TestRenameNeverOverwrites(t *testing.T) {
	dir := t.TempDir()
	a, b := filepath.Join(dir, "a.txt"), filepath.Join(dir, "b.txt")
	os.WriteFile(a, []byte("a"), 0o644)
	os.WriteFile(b, []byte("b"), 0o644)
	if _, err := Rename(a, "b.txt"); err == nil {
		t.Fatal("rename over an existing file must fail")
	}
	moved, err := Rename(a, "../"+filepath.Base(dir)+"/sub/c.txt")
	if err != nil || moved != filepath.Join(dir, "sub", "c.txt") {
		t.Fatalf("rename to relative path: %s %v", moved, err)
	}
	if data, _ := os.ReadFile(moved); string(data) != "a" {
		t.Fatal("content lost")
	}
}

func TestTrashMovesInsteadOfDeleting(t *testing.T) {
	dir := t.TempDir()
	trash := t.TempDir()
	path := filepath.Join(dir, "gone.txt")
	os.WriteFile(path, []byte("keep me"), 0o644)
	os.WriteFile(filepath.Join(trash, "gone.txt"), []byte("older"), 0o644)
	if err := MoveToTrash(path, trash); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err == nil {
		t.Fatal("file still in place")
	}
	entries, _ := os.ReadDir(trash)
	if len(entries) != 2 {
		t.Fatalf("trash should keep both files, has %d", len(entries))
	}
}
