package layout

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"tie/internal/ui"
	"tie/internal/ui/icons"
	"tie/internal/ui/theme"
)

const (
	gripHeight  = 3
	notDragging = -1
)

type Divider struct {
	ui.Placed
	hover    bool
	dragFrom int
}

type Resize struct {
	Width    int
	Finished bool
}

func NewDivider() *Divider { return &Divider{dragFrom: notDragging} }

func (p *Divider) Update(msg tea.Msg) ui.Reply {
	switch msg := msg.(type) {
	case ui.Away:
		p.hover = false
	case tea.MouseMsg:
		if p.Captures(msg) {
			change := Resize{Width: msg.X - p.dragFrom, Finished: msg.Action == tea.MouseActionRelease}

			if change.Finished {
				p.dragFrom = notDragging
			}

			return ui.Send(change)
		}

		p.hover = true

		if ui.IsLeftClick(msg) {
			p.dragFrom = msg.X - p.Area.X
		}
	}

	return ui.Reply{}
}

func (p *Divider) Captures(msg tea.MouseMsg) bool { return p.dragging() && !ui.IsClick(msg) }

func (p *Divider) dragging() bool { return p.dragFrom != notDragging }

func (p *Divider) ResizesAt(x, y int) bool { return p.dragging() || p.Area.Contains(x, y) }

func (p *Divider) View() string {
	style := lipgloss.NewStyle().Foreground(theme.Border)

	if p.hover || p.dragging() {
		style = style.Foreground(theme.Accent)
	}

	rows := make([]string, p.Area.H)
	gripTop := (len(rows) - gripHeight) / 2

	for y := range rows {
		glyph := icons.UI().Resize

		if y >= gripTop && y < gripTop+gripHeight {
			glyph = icons.UI().Grip
		}

		rows[y] = style.Render(glyph)
	}

	return strings.Join(rows, "\n")
}
