package media

import (
	"bytes"
	"encoding/base64"
	"image/png"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/ansi/kitty"

	"tie/config"
	"tie/internal/ui/icons"
	"tie/internal/ui/media/internal/graphics"
)

func TestBundledIconsDrawOnceInOneCell(t *testing.T) {
	var out bytes.Buffer
	k := graphics.NewKitty(&out, false)
	draw := iconDrawer(k)
	entries, err := iconFiles.ReadDir("assets")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		name, svg := strings.CutSuffix(entry.Name(), ".svg")
		if !svg {
			continue
		}
		out.Reset()
		cell := draw(name, "#abcdef")
		if ansi.StringWidth(cell) != 1 || !strings.ContainsRune(cell, kitty.Placeholder) {
			t.Errorf("%s: invalid cell %q", name, cell)
			continue
		}
		sent := out.Len()
		if draw(name, "#abcdef") != cell || out.Len() != sent {
			t.Errorf("%s sent twice", name)
		}
		var data strings.Builder
		for _, part := range strings.Split(out.String(), "\x1b\\") {
			_, payload, _ := strings.Cut(part, ";")
			data.WriteString(payload)
		}
		img, err := png.Decode(base64.NewDecoder(base64.StdEncoding, strings.NewReader(data.String())))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		visible := 0
		for y := 0; y < img.Bounds().Dy(); y++ {
			for x := 0; x < img.Bounds().Dx(); x++ {
				_, _, _, a := img.At(x, y).RGBA()
				if a > 0 {
					visible++
				}
			}
		}
		if visible == 0 || visible == img.Bounds().Dx()*img.Bounds().Dy() {
			t.Errorf("%s has %d painted pixels", name, visible)
		}
	}
	out.Reset()
	k.Cleanup()
	if !strings.Contains(out.String(), "a=d,d=I") {
		t.Fatal("no icon cleanup")
	}
}

func TestGraphicsAndPlainIconsKeepTheSameWidths(t *testing.T) {
	cfg := config.Default()
	defer icons.Configure(cfg.Icons)
	var out bytes.Buffer
	samples := func() []string {
		return []string{
			icons.For("main.go", false, false).Glyph,
			icons.For("src", true, true).Glyph,
			icons.UI().Settings,
			icons.UI().Kinds["method"].Glyph,
			icons.UI().Alerts["tip"],
		}
	}

	icons.ConfigureWith(cfg.Icons, iconDrawer(graphics.NewKitty(&out, false)))

	for _, cell := range samples() {
		if ansi.StringWidth(cell) != 1 || !strings.ContainsRune(cell, kitty.Placeholder) {
			t.Fatalf("invalid graphic %q", cell)
		}
	}

	icons.Configure(cfg.Icons)

	for _, cell := range samples() {
		if len(cell) != 1 || cell[0] < '!' || cell[0] > '~' {
			t.Fatalf("invalid fallback %q", cell)
		}
	}
}

func TestIconTerminalSupport(t *testing.T) {
	for _, tc := range []struct {
		program, version, term, mode string
		want                         bool
	}{
		{"ghostty", "", "", "", true},
		{"ghostty", "", "", "ascii", false},
		{"", "", "xterm-kitty", "", true},
		{"iTerm.app", "3.5.0", "", "", false},
		{"iTerm.app", "3.6.1", "", "", true},
		{"Apple_Terminal", "", "", "", false},
		{"WezTerm", "", "xterm-256color", "", false},
	} {
		env := map[string]string{"TERM_PROGRAM": tc.program, "TERM_PROGRAM_VERSION": tc.version, "TERM": tc.term, "TIE_ICONS": tc.mode}

		if imageIcons(func(k string) string { return env[k] }) != tc.want {
			t.Errorf("wrong icon mode for %v", env)
		}
	}
}
