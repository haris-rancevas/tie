package statusbar

import (
	"tie/config"
	"tie/internal/ui"
)

type Run struct{ Action string }

type Model struct {
	ui.Placed
	bar     bar
	context Context
	cfg     *config.Config
	sources map[string]source
}

func New(cfg *config.Config) *Model {
	m := &Model{cfg: cfg}
	m.sources = m.sourcesForLayout()

	return m
}
