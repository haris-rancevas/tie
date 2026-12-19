package routing

import (
	"testing"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/x/ansi"

	"tie/config"
	"tie/internal/core/update"
)

func TestTheUpdateSpinnerTurnsOnlyOnItsOwnTicks(t *testing.T) {
	m := New(t.TempDir(), nil, config.Default())
	m.chosenUpdate = &update.AvailableMsg{Release: update.Release{Version: "v9.0.0"}}
	m.installUpdate()
	first := ansi.Strip(m.installing.View())
	m.spinUpdate(spinner.TickMsg{ID: m.updateSpinner.ID()})
	turned := ansi.Strip(m.installing.View())

	if turned == first {
		t.Fatalf("a tick should turn the spinner:\n%s", turned)
	}

	m.spinUpdate(spinner.TickMsg{ID: m.updateSpinner.ID() + 1})

	if ansi.Strip(m.installing.View()) != turned {
		t.Fatal("another spinner's tick should not turn the update spinner")
	}
}
