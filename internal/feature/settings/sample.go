package settings

import (
	"strings"

	"github.com/alecthomas/chroma/v2/styles"

	"tie/config"
	"tie/internal/feature/editor"
	"tie/internal/feature/settings/internal/panel"
)

const autoSyntaxTheme = "auto"

func choiceSets() map[string][]string {
	return map[string][]string{
		"syntaxThemes": append([]string{autoSyntaxTheme}, styles.Names()...),
	}
}

func codeSample(cfg *config.Config, panel *panel.Model) func(width int) string {
	return func(width int) string {
		sample := config.PreviewSample()
		e := editor.New(config.PreviewSampleName, sample, cfg.Resolve(panel.Settings()), nil)
		e.SetSize(width, strings.Count(sample, "\n"))

		return e.View(false)
	}
}
