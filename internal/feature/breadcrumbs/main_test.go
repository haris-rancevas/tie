package breadcrumbs

import (
	"testing"

	"tie/config"
	"tie/internal/ui"
)

func TestMain(m *testing.M) {
	ui.Configure(config.Builtin())

	m.Run()
}
