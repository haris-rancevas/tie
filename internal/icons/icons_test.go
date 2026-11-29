package icons

import "testing"

func TestFor(t *testing.T) {
	cases := []struct {
		path      string
		dir, open bool
		want      Icon
	}{
		{"x/main.go", false, false, byExt[".go"]},
		{"GO.MOD", false, false, byName["go.mod"]},
		{"README", false, false, file},
		{"src", true, false, folder},
		{"src", true, true, folderOpen},
	}
	for _, c := range cases {
		if got := For(c.path, c.dir, c.open); got != c.want {
			t.Errorf("%s: got %v want %v", c.path, got, c.want)
		}
	}
}
