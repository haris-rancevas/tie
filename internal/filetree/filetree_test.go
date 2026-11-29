package filetree

import (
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
	m := New(fixture(t))
	if got := names(m); got != "src,a.md,b.go" {
		t.Fatalf("got %s", got)
	}
}

func TestKeyboardExpandOpenCollapse(t *testing.T) {
	m := New(fixture(t))
	m.SetSize(30, 10)
	m.Key("enter") // expand src
	if got := names(m); got != "src,>deep,>main.go,a.md,b.go" {
		t.Fatalf("expand: %s", got)
	}
	m.Key("down")
	m.Key("down")
	if open := m.Key("enter"); filepath.Base(open) != "main.go" {
		t.Fatalf("open: %q", open)
	}
	m.Key("left") // file -> jump to parent
	if m.Cursor != 0 {
		t.Fatalf("parent: cursor %d", m.Cursor)
	}
	m.Key("left") // collapse
	if got := names(m); got != "src,a.md,b.go" {
		t.Fatalf("collapse: %s", got)
	}
}

func TestMouseRowsAndScroll(t *testing.T) {
	m := New(fixture(t))
	m.SetSize(30, 3) // title + 2 rows
	if m.NodeAt(0) != -1 || m.NodeAt(1) != 0 || m.NodeAt(9) != -1 {
		t.Fatal("NodeAt mapping")
	}
	m.Scroll(5)
	if m.Top != 1 { // 3 nodes, 2 rows visible
		t.Fatalf("scroll clamp: top %d", m.Top)
	}
	if open := m.Activate(m.NodeAt(2)); filepath.Base(open) != "b.go" {
		t.Fatalf("click open: %q", open)
	}
	if v := m.View(true); !strings.Contains(v, "b.go") || strings.Contains(v, "src") {
		t.Fatalf("view should show scrolled rows:\n%s", v)
	}
}
