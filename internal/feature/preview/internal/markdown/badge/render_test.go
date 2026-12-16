package badge

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestEscapedBadgeText(t *testing.T) {
	got := ansi.Strip(Render("https://img.shields.io/badge/go__test-100%25_passing-green", "fallback"))
	if strings.TrimSpace(got) != "go_test 100% passing" {
		t.Fatalf("badge %q", got)
	}
}

func TestFadingBlendsAColourTowardsThePage(t *testing.T) {
	if got := mix("#ffffff", "#000000", fadedShare); got != "#a6a6a6" {
		t.Fatalf("got %s", got)
	}

	if got := mix("white", "#000000", fadedShare); got != "white" {
		t.Fatalf("a colour that is not hex should stay as it is, got %s", got)
	}
}
