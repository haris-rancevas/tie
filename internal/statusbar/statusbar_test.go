package statusbar

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"ide/config"
	"ide/internal/theme"
)

const width = 40

func TestLeftAndRightSegmentsWithClickableActions(t *testing.T) {
	var bar Bar
	sources := map[string]Source{
		"name":  func() Segment { return Plain("main.go") },
		"lines": func() Segment { return Clickable("LF", "toggle", theme.StatusMuted) },
		"empty": func() Segment { return Segment{} },
	}
	line := ansi.Strip(bar.View(width, config.StatusBar{Left: []string{"name", "empty"}, Right: []string{"lines", "unknown"}}, sources))
	if len([]rune(line)) != width || !strings.HasPrefix(strings.TrimSpace(line), "main.go") || !strings.HasSuffix(strings.TrimSpace(line), "LF") {
		t.Fatalf("line %q", line)
	}
	if got := bar.ActionAt(strings.Index(line, "LF")); got != "toggle" {
		t.Fatalf("action at LF %q", got)
	}
	if got := bar.ActionAt(strings.Index(line, "main.go")); got != "" {
		t.Fatalf("plain text should not be clickable, got %q", got)
	}
}
