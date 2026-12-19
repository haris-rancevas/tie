package media

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"tie/internal/ui"
	"tie/internal/ui/theme"
)

const (
	playPauseKey     = " "
	openElsewhereKey = "enter"
	noButton         = -1
	buttonPadding    = 1
)

// OpenElsewhere asks for a file tie can't play to open in its app.
type OpenElsewhere struct{ Path string }

type Slot struct {
	ui.Placed
	current   func() *Viewer
	buttonRow int
	button    ui.Span
	hovered   bool
}

func NewSlot(current func() *Viewer) *Slot { return &Slot{current: current, buttonRow: noButton} }

func (s *Slot) Update(msg tea.Msg) ui.Reply {
	v := s.current()

	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == playPauseKey {
			return ui.Run(v.TogglePlay())
		}

		if msg.String() == openElsewhereKey && v.app != "" {
			return ui.Send(OpenElsewhere{Path: v.path})
		}
	case tea.MouseMsg:
		s.hovered = s.ClickableAt(msg.X, msg.Y)

		if ui.IsLeftClick(msg) && s.hovered {
			return ui.Send(ui.TakeFocus{}, OpenElsewhere{Path: v.path})
		}
	case ui.Away:
		s.hovered = false
	}

	return ui.Reply{}
}

func (s *Slot) ClickableAt(x, y int) bool {
	return s.buttonRow != noButton && y-s.Area.Y == s.buttonRow && s.button.Contains(x-s.Area.X)
}

func (s *Slot) View() string {
	v := s.current()
	s.buttonRow = noButton

	if v.app == "" {
		return v.View(s.Area.W, s.Area.H)
	}

	label := openIn + v.app
	button := theme.Button(true, s.hovered).Render(label)
	view := lipgloss.Place(s.Area.W, s.Area.H, lipgloss.Center, lipgloss.Center, lipgloss.JoinVertical(lipgloss.Center, v.notice, "", button))
	s.locateButton(view, label)

	return view
}

// locateButton finds where the button was drawn, so clicks hit exactly what is on screen.
func (s *Slot) locateButton(view, label string) {
	for row, line := range strings.Split(view, "\n") {
		plain := ansi.Strip(line)

		if i := strings.Index(plain, label); i >= 0 {
			start := ansi.StringWidth(plain[:i]) - buttonPadding
			s.buttonRow, s.button = row, ui.Span{Start: start, End: start + ansi.StringWidth(label) + 2*buttonPadding}

			return
		}
	}
}
