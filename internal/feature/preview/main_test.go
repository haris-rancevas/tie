package preview

import (
	"testing"

	"tie/config"
	"tie/internal/ui"
	"tie/internal/ui/media"
)

func TestMain(m *testing.M) {
	ui.Configure(config.Builtin())
	media.SetQuality(config.Builtin().Settings.MediaQuality)

	m.Run()
}
