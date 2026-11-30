package langserver

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"ide/config"
	"ide/internal/editor"
)

func goEditor() *editor.Model {
	return editor.New("x.go", "package x\n", config.Default().ResolvedSettings(), nil)
}

func TestLabelShowsTheServerState(t *testing.T) {
	s, e := New("."), goEditor()
	cases := map[status]string{running: "gopls ●", unavailable: "gopls unavailable", notStarted: ""}
	for state, want := range cases {
		s.servers["go"] = server{status: state}
		if got := ansi.Strip(s.Label(e)); got != want {
			t.Errorf("status %d: label %q, want %q", state, got, want)
		}
	}
}

func TestSpinnerAnimatesWhileTheServerStarts(t *testing.T) {
	s, e := New("."), goEditor()
	s.servers["go"] = server{status: starting}
	first := s.Label(e)
	s.Update(s.spinner.Tick(), nil, nil)
	if s.Label(e) == first || !strings.Contains(s.Label(e), "gopls") {
		t.Fatalf("spinner should animate: %q -> %q", first, s.Label(e))
	}
}

func TestPopupNeverCoversTheAnchorLineOrBars(t *testing.T) {
	const width, height, top = 100, 24, 1
	bottom := height - 2
	rows := make([]string, height)
	for i := range rows {
		rows[i] = strings.Repeat(".", width)
	}
	screen := strings.Join(rows, "\n")
	popup := New(".").renderPopup(strings.Repeat("line of docs\n\n", 12))
	for _, anchor := range []int{2, 10, 21} {
		lines := strings.Split(ansi.Strip(placePopup(screen, popup, 40, anchor, width, top, bottom)), "\n")
		if strings.ContainsAny(string([]rune(lines[anchor])[40:]), "│╭╰─") {
			t.Errorf("anchor %d covered: %q", anchor, lines[anchor])
		}
		if lines[0] != rows[0] || lines[height-1] != rows[height-1] {
			t.Errorf("anchor %d: bars covered", anchor)
		}
		joined := strings.Join(lines, "\n")
		if strings.Count(joined, "╭") != 1 || strings.Count(joined, "╰") != 1 {
			t.Errorf("anchor %d: popup frame incomplete", anchor)
		}
	}
}

func TestHoverLinksShowOnlyTheirText(t *testing.T) {
	box := ansi.Strip(New(".").renderPopup("See [https://example.com/x](https://example.com/x) and [Open](file:///a/b.go#1,2)."))
	if strings.Count(box, "https://example.com/x") != 1 || strings.Contains(box, "file://") {
		t.Fatalf("links:\n%s", box)
	}
}

func TestHoverPopupIsCompact(t *testing.T) {
	box := ansi.Strip(New(".").renderPopup("```go\nfunc Println(a ...any)\n```\n\n---\n\n### Details\n\nPrints things."))
	lines := strings.Split(box, "\n")
	if strings.TrimSpace(strings.Trim(lines[1], "│")) == "" {
		t.Fatalf("first content row should not be blank:\n%s", box)
	}
	if strings.Contains(box, "---") || strings.Contains(box, "###") {
		t.Fatalf("markdown syntax leaked into the popup:\n%s", box)
	}
	if !strings.Contains(box, "func Println(a ...any)") || !strings.Contains(box, "Prints things.") {
		t.Fatalf("content missing:\n%s", box)
	}
}
