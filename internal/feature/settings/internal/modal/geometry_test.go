package modal

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"tie/config"
	"tie/internal/feature/settings/internal/panel"
)

const headerHeight = 2

func window() Geometry { return Geometry{W: 160, H: 40, HeaderHeight: headerHeight} }

func testPanel() *panel.Model { return panel.New(config.Default(), nil) }

func blank(w Geometry) string {
	return strings.TrimSuffix(strings.Repeat(strings.Repeat(" ", w.W)+"\n", w.H), "\n")
}

func TestTheWindowIsCentredWithAMarginAround(t *testing.T) {
	w := window()
	f := w.frame()

	if left, right := f.X, w.W-f.X-f.W; left != right && left != right-1 || left < marginX {
		t.Fatalf("frame %+v is not centred with a margin on a %d wide screen", f, w.W)
	}

	if above, below := f.Y, w.H-f.Y-f.H; f.H != maxHeight || above != below && above != below-1 {
		t.Fatalf("frame %+v on a tall screen should be a centred dialog %d rows high", f, maxHeight)
	}

	short := Geometry{W: 160, H: 20, HeaderHeight: headerHeight}.frame()

	if short.Y != marginY || short.Y+short.H != 20-marginY {
		t.Fatalf("frame %+v on a short screen should leave a margin above and below", short)
	}
}

func TestTheSectionListStartsBelowAHeaderAsTallAsTheExplorers(t *testing.T) {
	w := window()

	if got := w.sections().Y - w.inner().Y; got != headerHeight {
		t.Fatalf("sections start %d rows below the header, want %d", got, headerHeight)
	}
}

func TestDrawingShowsTheHeaderAndSections(t *testing.T) {
	w := window()
	screen := strings.Split(ansi.Strip(w.Draw(blank(w), testPanel())), "\n")

	if !strings.Contains(screen[w.inner().Y], title) {
		t.Fatalf("header row %q has no %q", screen[w.inner().Y], title)
	}

	if !strings.Contains(screen[w.sections().Y+1], "Editor") {
		t.Fatalf("second section row %q is not Editor", screen[w.sections().Y+1])
	}
}

func TestPointingFindsTheBackButtonAndSections(t *testing.T) {
	w, p := window(), testPanel()
	in, sections := w.inner(), w.sections()

	if !w.onBack(in.X, in.Y) || w.onBack(in.X, in.Y+1) {
		t.Fatal("the back button is the header row only")
	}

	if row, on := w.sectionAt(p, sections.X, sections.Y+1); !on || row != 1 {
		t.Fatalf("second section row gives %d (on %v)", row, on)
	}

	if _, on := w.sectionAt(p, sections.X, sections.Y+p.SectionCount()); on {
		t.Fatal("the space below the last section is not a section")
	}
}
