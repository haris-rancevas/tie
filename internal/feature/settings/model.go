package settings

import (
	"tie/config"
	"tie/internal/feature/settings/internal/modal"
	"tie/internal/feature/settings/internal/panel"
	"tie/internal/ui"
)

type Model struct {
	panel  *panel.Model
	window modal.Geometry
}

type Applied struct {
	Settings config.Settings
	Keymap   config.Keymap
}

type Closed struct{}

func New(cfg *config.Config, version string) *Model {
	p := panel.New(cfg, choiceSets())
	p.SetPreview(codeSample(cfg, p))
	p.SetVersion(version)

	return &Model{panel: p}
}

func (m *Model) SetSize(width, height, header int) {
	m.window.W, m.window.H, m.window.HeaderHeight = width, height, header
}

func (m *Model) Pointer(x, y int) string { return ui.HandIf(m.window.ClickableAt(m.panel, x, y)) }

func (m *Model) Recording() bool { return m.panel.Recording() }

func Options(cfg *config.Config) []panel.Option { return panel.New(cfg, choiceSets()).Options() }

func With(cfg *config.Config, key string, value any) config.Settings {
	return panel.New(cfg, choiceSets()).With(key, value)
}

func (m *Model) Overlay(screen string) string { return m.window.Draw(screen, m.panel) }
