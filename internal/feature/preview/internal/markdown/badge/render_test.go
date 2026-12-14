package badge

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestEscapedBadgeText(t *testing.T) {
	got := ansi.Strip(Render("https://img.shields.io/badge/go__test-100%25_passing-green", "fallback"))
	if strings.TrimSpace(got) != "go_test  100% passing" {
		t.Fatalf("badge %q", got)
	}
}
