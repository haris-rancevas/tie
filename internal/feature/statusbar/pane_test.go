package statusbar

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"tie/config"
	"tie/internal/ui"
	"tie/internal/ui/icons"
)

const (
	footerWidth = 120
	footerLeft  = 12
)

func TestClickingAFooterActionAsksToRunIt(t *testing.T) {
	cfg := config.Default()
	cfg.Settings.StatusBar = config.StatusBar{Right: []string{"settings"}}
	p := New(cfg)
	p.SetArea(ui.Area{X: footerLeft, W: footerWidth, H: 1})
	line := ansi.Strip(p.View())
	at := strings.Index(line, icons.UI().Settings)

	if at < 0 {
		t.Fatalf("no settings button in %q", line)
	}

	x := footerLeft + ansi.StringWidth(line[:at])
	reply := p.Update(tea.MouseMsg{X: x, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})

	if len(reply.Msgs) != 1 || reply.Msgs[0] != (Run{Action: "settings"}) {
		t.Fatalf("reply %+v at %d, want the settings action run", reply.Msgs, x)
	}
}

func TestBranchHoverAndPointerFollowTheVisibleName(t *testing.T) {
	cfg := config.Default()
	cfg.Settings.StatusBar = config.StatusBar{Left: []string{"gitBranch"}}
	p := New(cfg)
	p.Update(Context{Branch: "main"})
	p.SetArea(ui.Area{X: footerLeft, W: footerWidth, H: 1})
	row := ansi.Strip(p.View())
	at := strings.Index(row, "main")

	if at < 0 || strings.Contains(row, icons.UI().Copy) {
		t.Fatalf("expected a branch without its hover mark in %q", row)
	}

	x := footerLeft + ansi.StringWidth(row[:at])
	move := tea.MouseMsg{X: x, Action: tea.MouseActionMotion}
	p.Update(move)

	if p.Pointer(x, 0) != ui.PointerHand || !strings.Contains(p.View(), icons.UI().Copy) {
		t.Fatal("pointing at the branch should show the hand and copy mark")
	}

	p.Update(ui.Away(move))

	if p.Pointer(footerLeft+footerWidth-1, 0) != ui.PointerDefault || strings.Contains(p.View(), icons.UI().Copy) {
		t.Fatal("leaving the branch should clear the hover")
	}
}
