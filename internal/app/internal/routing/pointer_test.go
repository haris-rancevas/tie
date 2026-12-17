package routing_test

import (
	"path/filepath"
	"testing"

	"tie/internal/app/internal/testkit"
	"tie/internal/app/internal/window"
)

func TestThePointerIsAHandOnlyOverWhatAClickActsOn(t *testing.T) {
	m, dir, _ := testkit.Setup(t)
	testkit.Deliver(m, m.Session.OpenFile(filepath.Join(dir, "a.txt"), false))
	m.View()

	cases := []struct {
		name string
		x, y int
		want string
	}{
		{"a tab", testkit.TabCenter(t, m, 0), testkit.TabBarY, "pointer"},
		{"an explorer row", window.SidebarPadding + 1, testkit.TreeY(0), "pointer"},
		{"editor text", m.EditorX() + 10, window.EditorTop + 1, "default"},
		{"the explorer's edge", m.HandleX(), window.EditorTop + 1, "ew-resize"},
	}

	for _, c := range cases {
		if got := m.PointerAt(c.x, c.y); got != c.want {
			t.Errorf("over %s the pointer is %q, want %q", c.name, got, c.want)
		}
	}
}
