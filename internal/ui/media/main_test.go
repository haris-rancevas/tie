package media

import (
	"testing"

	"tie/config"
	"tie/internal/ui"
)

func TestMain(m *testing.M) {
	ui.Configure(config.Builtin())
	SetQuality(config.Builtin().Settings.MediaQuality)

	m.Run()
}
