package ui

import (
	"tie/config"
	"tie/internal/ui/icons"
	"tie/internal/ui/theme"
)

func Configure(cfg *config.Config) {
	theme.Apply(cfg.Theme)
	icons.Configure(cfg.Icons)
}
