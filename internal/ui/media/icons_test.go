package media

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/png"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/ansi/kitty"
	"github.com/muesli/termenv"

	"tie/config"
	"tie/internal/ui/icons"
	"tie/internal/ui/media/internal/graphics"
	"tie/internal/ui/theme"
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
		cell := draw(name, "#abcdef", 1)
		if ansi.StringWidth(cell) != 1 || !strings.ContainsRune(cell, kitty.Placeholder) {
			t.Errorf("%s: invalid cell %q", name, cell)
			continue
		}
		sent := out.Len()
		if draw(name, "#abcdef", 1) != cell || out.Len() != sent {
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
		var ink image.Rectangle
		for y := 0; y < img.Bounds().Dy(); y++ {
			for x := 0; x < img.Bounds().Dx(); x++ {
				_, _, _, a := img.At(x, y).RGBA()
				if a > 0 {
					visible++
					ink = ink.Union(image.Rect(x, y, x+1, y+1))
				}
			}
		}
		if visible == 0 || visible == img.Bounds().Dx()*img.Bounds().Dy() {
			t.Errorf("%s has %d painted pixels", name, visible)
		}
		if name == "search" {
			if max(ink.Dx(), ink.Dy()) < 40 {
				t.Errorf("%s should fill the 48px canvas, got %v", name, ink)
			}
		}
	}
	out.Reset()
	k.Cleanup()
	if !strings.Contains(out.String(), "a=d,d=I") {
		t.Fatal("no icon cleanup")
	}
}

func TestNavigationFallbackMatchesItsLabel(t *testing.T) {
	defer lipgloss.SetColorProfile(lipgloss.ColorProfile())
	lipgloss.SetColorProfile(termenv.TrueColor)
	for _, style := range []lipgloss.Style{theme.Tab, theme.TabHover, theme.TreeSel} {
		if got := icons.BackButton(style); got != style.Render(" ← ") {
			t.Errorf("back fallback %q does not match label", got)
		}
	}
}

func TestNavigationGraphicsCacheEachStateColor(t *testing.T) {
	cfg := config.Default()
	defer icons.Configure(cfg.Icons)
	var out bytes.Buffer
	icons.ConfigureWith(cfg.Icons, iconDrawer(graphics.NewKitty(&out, false)))
	out.Reset()
	rest, hover := icons.BackButton(theme.Tab), icons.BackButton(theme.TabHover)
	if ansi.Strip(rest) != ansi.Strip(hover) || rest == hover || icons.BackButton(theme.Tab) != rest || icons.BackButton(theme.TabHover) != hover {
		t.Fatal("navigation state changed the placement or did not restore its color")
	}
	if uploads := strings.Count(out.String(), "\x1b_Ga=T,"); uploads != 1 {
		t.Fatalf("got %d additional uploads, want one per hover color and asset", uploads)
	}

	idle, active := icons.PaletteButton(icons.ButtonIdle), icons.PaletteButton(icons.ButtonActive)
	if lipgloss.Width(idle) != lipgloss.Width(active) || idle == active || icons.PaletteButton(icons.ButtonActive) != active {
		t.Fatal("an icon button should keep its width across states and reuse its images")
	}
}

func TestDefaultIconsUseTwoColumnsForGraphicsAndOneForText(t *testing.T) {
	cfg := config.Default()
	defer icons.Configure(cfg.Icons)
	var out bytes.Buffer
	samples := func() []string {
		return []string{
			icons.UI().Back, icons.UI().Palette, icons.UI().Warnings, icons.UI().Errors,
		}
	}

	icons.ConfigureWith(cfg.Icons, iconDrawer(graphics.NewKitty(&out, false)))

	if uploads := strings.Count(out.String(), "\x1b_Ga=T,"); uploads != 19 {
		t.Fatalf("default interface uploaded %d images, want one per asset and color", uploads)
	}
	ui := icons.UI()

	for i, cell := range append(samples(), ui.Copy, ui.Copied, ui.CopyHover, ui.GitHubLink, ui.FolderLink, ui.FileLink, ui.CheckboxOn, ui.CheckboxOff, ui.Files, icons.Alert("warning", theme.WarnFg)) {
		if ansi.StringWidth(cell) != 2 || strings.Count(cell, string(kitty.Placeholder)) != 2 {
			t.Errorf("graphic %d occupies %d columns, want 2", i, ansi.StringWidth(cell))
		}
	}

	icons.Configure(cfg.Icons)

	want := []string{"←", "⌘", "⚠", "⊗"}
	for i, cell := range samples() {
		if ansi.StringWidth(cell) != 1 || cell != want[i] {
			t.Fatalf("invalid fallback %q", cell)
		}
	}

	if ui := icons.UI(); ui.Copy != "Copy" || ui.GitHubLink+ui.FolderLink+ui.FileLink+icons.Alert("warning", theme.WarnFg) != "" {
		t.Fatalf("text terminals keep the Copy label and draw no link or alert icons")
	}
}

func TestIconTerminalSupport(t *testing.T) {
	for _, tc := range []struct {
		program, version, term, mode string
		want                         bool
	}{
		{"ghostty", "", "", "", true},
		{"ghostty", "", "", "text", false},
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

func TestIconCacheSeparatesPlacementWidths(t *testing.T) {
	var out bytes.Buffer
	draw := iconDrawer(graphics.NewKitty(&out, false))
	for _, cols := range []int{2, 1, 2, 1} {
		if got := ansi.StringWidth(draw("search", "#abcdef", cols)); got != cols {
			t.Fatalf("search width %d, want %d", got, cols)
		}
	}
	if uploads := strings.Count(out.String(), "\x1b_Ga=T,"); uploads != 2 {
		t.Fatalf("sent %d images, want one per width", uploads)
	}
}
