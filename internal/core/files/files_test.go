package files

import (
	"errors"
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

func TestAPathInsideARenamedFolderMovesWithIt(t *testing.T) {
	cases := map[string]string{"/p/src": "/p/lib", "/p/src/a.go": "/p/lib/a.go", "/p/srcs/a.go": "", "/p/other.go": ""}

	for path, want := range cases {
		got, moved := Moved(path, "/p/src", "/p/lib")

		if moved != (want != "") || got != want && moved {
			t.Errorf("Moved(%q) = %q, %v; want %q", path, got, moved, want)
		}
	}
}

func TestFolderOfAFileIsWhereItLives(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "a.txt")
	os.WriteFile(file, nil, 0o644)

	if FolderOf(file) != dir || FolderOf(dir) != dir {
		t.Fatalf("FolderOf(file) = %q, FolderOf(dir) = %q, want %q", FolderOf(file), FolderOf(dir), dir)
	}
}

func TestMoveIntoRefusesANameClashUntilAskedToReplace(t *testing.T) {
	dir := t.TempDir()
	source, folder := filepath.Join(dir, "notes.txt"), filepath.Join(dir, "docs")
	os.WriteFile(source, []byte("moved"), 0o644)
	os.MkdirAll(filepath.Join(folder, "notes.txt"), 0o755)

	if _, err := MoveInto(source, folder, false); !errors.Is(err, ErrExists) {
		t.Fatalf("a clash must be reported, got %v", err)
	}

	moved, err := MoveInto(source, folder, true)

	if data, _ := os.ReadFile(moved); err != nil || string(data) != "moved" {
		t.Fatalf("replace should put the moved file over the old folder: %s %v", moved, err)
	}
}

func TestMoveIntoNeverReplacesAFolderHoldingTheSource(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "a", "b", "a")
	os.MkdirAll(source, 0o755)

	if _, err := MoveInto(source, dir, true); err == nil {
		t.Fatal("replacing a folder that holds the source would delete it")
	}

	if _, err := os.Stat(source); err != nil {
		t.Fatal("source lost")
	}
}

func TestStaysWhenDroppedIntoItsOwnFolderOrInsideItself(t *testing.T) {
	dir := t.TempDir()
	folder := filepath.Join(dir, "docs")

	for _, into := range []string{dir, folder, filepath.Join(folder, "drafts")} {
		if !Stays(folder, into) {
			t.Errorf("docs dropped into %s should stay", into)
		}
	}

	if Stays(folder, filepath.Join(dir, "src")) {
		t.Error("docs dropped into src should move")
	}
}

func TestMoveIntoKeepsTheOldItemWhenTheMoveFails(t *testing.T) {
	dir := t.TempDir()
	locked, folder := filepath.Join(dir, "locked"), filepath.Join(dir, "docs")
	source := filepath.Join(locked, "notes.txt")
	os.MkdirAll(locked, 0o755)
	os.MkdirAll(folder, 0o755)
	os.WriteFile(source, []byte("moved"), 0o644)
	os.WriteFile(filepath.Join(folder, "notes.txt"), []byte("old"), 0o644)
	os.Chmod(locked, 0o555)
	defer os.Chmod(locked, 0o755)

	moved, err := MoveInto(source, folder, true)

	if data, _ := os.ReadFile(filepath.Join(folder, "notes.txt")); err == nil || moved != "" || string(data) != "old" {
		t.Fatalf("a failed move must keep the old item, got %q %v %q", moved, err, data)
	}

	if entries, _ := os.ReadDir(folder); len(entries) != 1 {
		t.Fatalf("no temporary leftovers expected: %v", entries)
	}
}

func TestMoveIntoNeverDeletesThroughASymlinkToTheSource(t *testing.T) {
	dir := t.TempDir()
	source, keep := filepath.Join(dir, "a"), filepath.Join(dir, "a", "a", "keep")
	os.MkdirAll(filepath.Dir(keep), 0o755)
	os.WriteFile(keep, []byte("x"), 0o644)
	link := filepath.Join(dir, "link")
	os.Symlink(source, link)

	if _, err := MoveInto(source, link, true); err == nil {
		t.Fatal("moving a folder into itself through a link must fail")
	}

	if _, err := os.Stat(keep); err != nil {
		t.Fatal("keep was deleted")
	}

	if !Stays(source, link) {
		t.Fatal("a link to the source's own folder is the same as dropping into itself")
	}
}
