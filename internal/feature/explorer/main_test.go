package explorer

import (
	"os"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"tie/config"
	"tie/internal/ui"
)

func TestMain(m *testing.M) {
	ui.Configure(config.Builtin())

	lipgloss.SetColorProfile(termenv.TrueColor)
	os.Exit(m.Run())
}
