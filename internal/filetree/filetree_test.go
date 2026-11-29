package filetree

import (
	"github.com/charmbracelet/x/ansi"
	"ide/internal/git"

	"ide/config"

	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fixture(t *testing.T) string {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "src", "deep"), 0o755)
	os.MkdirAll(filepath.Join(dir, ".git"), 0o755)
	for _, f := range []string{"b.go", "a.md", "src/main.go", ".env"} {
		os.WriteFile(filepath.Join(dir, f), []byte("x"), 0o644)
	}
	return dir
}

func names(m *Model) string {
	var out []string
	for _, n := range m.Nodes {
		out = append(out, strings.Repeat(">", n.Depth)+filepath.Base(n.Path))
	}
	return strings.Join(out, ",")
}

func TestListsDirsFirstAndHidesDotfiles(t *testing.T) {
	m := New(fixture(t), false, config.Default().Keymap.Tree)
	if got := names(m); got != "src,a.md,b.go" {
		t.Fatalf("got %s", got)
	}
}

func TestKeyboardExpandOpenCollapse(t *testing.T) {
	m := New(fixture(t), false, config.Default().Keymap.Tree)
	m.SetSize(30, 10)
	m.Key("enter")
	if got := names(m); got != "src,>deep,>main.go,a.md,b.go" {
		t.Fatalf("expand: %s", got)
	}
	m.Key("down")
	m.Key("down")
	if open := m.Key("enter"); filepath.Base(open) != "main.go" {
		t.Fatalf("open: %q", open)
	}
	m.Key("left")
	if m.Cursor != 0 {
		t.Fatalf("parent: cursor %d", m.Cursor)
	}
	m.Key("left")
	if got := names(m); got != "src,a.md,b.go" {
		t.Fatalf("collapse: %s", got)
	}
}

func TestMouseRowsAndScroll(t *testing.T) {
	m := New(fixture(t), false, config.Default().Keymap.Tree)
	m.SetSize(30, 2)
	if m.NodeAt(0) != 0 || m.NodeAt(1) != 1 || m.NodeAt(9) != -1 || m.NodeAt(-1) != -1 {
		t.Fatal("NodeAt mapping")
	}
	m.Scroll(5)
	if m.FirstVisible != 1 {
		t.Fatalf("scroll clamp: top %d", m.FirstVisible)
	}
	if open := m.Activate(m.NodeAt(1)); filepath.Base(open) != "b.go" {
		t.Fatalf("click open: %q", open)
	}
	if v := m.View(true); !strings.Contains(v, "b.go") || strings.Contains(v, "src") {
		t.Fatalf("view should show scrolled rows:\n%s", v)
	}
}

func TestShowHiddenListsDotfiles(t *testing.T) {
	m := New(fixture(t), true, config.Default().Keymap.Tree)
	if got := names(m); got != ".git,src,.env,a.md,b.go" {
		t.Fatalf("got %s", got)
	}
}

func TestTreeKeysComeFromKeymap(t *testing.T) {
	m := New(fixture(t), false, map[string]string{"x": "down", "o": "toggleOrOpen"})
	m.SetSize(30, 10)
	m.Key("x")
	m.Key("down")
	if open := m.Key("o"); filepath.Base(open) != "a.md" {
		t.Fatalf("custom keys: opened %q", open)
	}
}

func TestPagingAndRefresh(t *testing.T) {
	m := New(fixture(t), false, config.Default().Keymap.Tree)
	m.SetSize(30, 2)
	m.Key("pgdown")
	if m.Cursor != 2 {
		t.Fatalf("pgdown cursor %d", m.Cursor)
	}
	m.Key("pgup")
	if m.Cursor != 0 {
		t.Fatalf("pgup cursor %d", m.Cursor)
	}
	m.Key("ctrl+r")
	if names(m) != "src,a.md,b.go" {
		t.Fatal("refresh changed listing")
	}
}

func TestLongNamesAreTruncated(t *testing.T) {
	if got := truncate("abcdefgh", 5); got != "abcd…" {
		t.Fatalf("got %q", got)
	}
	if truncate("abc", 0) != "" || truncate("abc", 5) != "abc" {
		t.Fatal("edge cases")
	}
}

func TestRightExpandsThenDoesNothingThenOpensFiles(t *testing.T) {
	m := New(fixture(t), false, config.Default().Keymap.Tree)
	m.SetSize(30, 10)
	m.Key("right")
	m.Key("right")
	if got := names(m); got != "src,>deep,>main.go,a.md,b.go" {
		t.Fatalf("right twice should leave src expanded: %s", got)
	}
	m.Key("down")
	m.Key("down")
	if open := m.Key("right"); filepath.Base(open) != "main.go" {
		t.Fatalf("right on a file opens it, got %q", open)
	}
}

func TestGitStatusBadgesAndChangedFolders(t *testing.T) {
	dir := fixture(t)
	m := New(dir, false, config.Default().Keymap.Tree)
	m.SetSize(30, 10)
	plainFolder := m.row(0, false)
	if strings.Contains(strings.ToUpper(ansi.Strip(m.View(false))), strings.ToUpper(filepath.Base(dir))) {
		t.Fatal("the project name must not be shown")
	}
	m.SetGitStatuses(map[string]git.FileStatus{
		filepath.Join(dir, "a.md"):        git.Modified,
		filepath.Join(dir, "src", "x.go"): git.Untracked,
	})
	if row := m.row(1, false); !strings.HasSuffix(strings.TrimRight(ansi.Strip(row), " "), "M") {
		t.Fatalf("modified file needs an M badge: %q", ansi.Strip(row))
	}
	if m.row(0, false) == plainFolder {
		t.Fatal("folder containing changes should be colored")
	}
}

func TestRevealExpandsParentsAndSelects(t *testing.T) {
	dir := fixture(t)
	m := New(dir, false, config.Default().Keymap.Tree)
	m.SetSize(30, 10)
	m.Reveal(filepath.Join(dir, "src", "deep"))
	if names(m) != "src,>deep,>main.go,a.md,b.go" || m.CurrentPath() != filepath.Join(dir, "src", "deep") {
		t.Fatalf("tree %s current %s", names(m), m.CurrentPath())
	}
	if m.CursorRow() != 1 {
		t.Fatalf("cursor row %d", m.CursorRow())
	}
}

func TestIgnoredPathsAreHiddenUnlessShown(t *testing.T) {
	dir := fixture(t)
	m := New(dir, false, config.Default().Keymap.Tree)
	m.SetIgnored(map[string]bool{filepath.Join(dir, "b.go"): true})
	if names(m) != "src,a.md" {
		t.Fatalf("ignored file still listed: %s", names(m))
	}
	m.ShowIgnored = true
	m.Refresh()
	if names(m) != "src,a.md,b.go" {
		t.Fatalf("show ignored: %s", names(m))
	}
}
