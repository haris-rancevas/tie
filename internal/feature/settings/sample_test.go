package settings

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"tie/config"
	"tie/internal/feature/settings/internal/panel"
)

const sampleWidth = 60

func TestSyntaxThemeChoicesStartWithAuto(t *testing.T) {
	themes := choiceSets()["syntaxThemes"]

	if len(themes) < 2 || themes[0] != autoSyntaxTheme {
		t.Fatalf("themes %v, want auto first then the named themes", themes)
	}
}

func TestCodeSampleDrawsThePreviewSample(t *testing.T) {
	cfg := config.Default()
	sample := ansi.Strip(codeSample(cfg, panel.New(cfg, nil))(sampleWidth))
	firstLine, _, _ := strings.Cut(config.PreviewSample(), "\n")

	if !strings.Contains(sample, strings.TrimSpace(firstLine)) {
		t.Fatalf("sample %q lacks its first line %q", sample, firstLine)
	}
}
