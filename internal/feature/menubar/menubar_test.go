package menubar

import (
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func drawn(b *Model) string { return ansi.Strip(b.titlesView()) }

func TestTitlesAreDrawnWithRoomAroundEach(t *testing.T) {
	b := New([]string{"File", "Edit"})

	if got, want := drawn(&b), " "+"  File  "+"  Edit  "; got != want {
		t.Fatalf("bar %q, want %q", got, want)
	}

	if b.titleWidth() != len(drawn(&b)) {
		t.Fatalf("width %d, but the bar draws %d cells", b.titleWidth(), len(drawn(&b)))
	}
}
