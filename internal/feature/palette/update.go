package palette

import (
	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/core/search"
)

func (p *Model) Update(msg tea.Msg) (Entry, bool, tea.Cmd) {
	if found, ok := msg.(search.FoundMsg); ok {
		if !found.Canceled() {
			p.showFound(found)
		}

		return Entry{}, false, nil
	}

	chosen, done := p.inputEvent(msg)

	if done {
		p.search.Stop()

		return chosen, true, nil
	}

	query, _ := p.searchQuery()

	return Entry{}, false, p.search.For(query)
}

func (p *Model) inputEvent(msg tea.Msg) (Entry, bool) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return p.key(msg)
	case tea.MouseMsg:
		return p.mouse(msg)
	}

	return Entry{}, false
}

func (p *Model) key(msg tea.KeyMsg) (Entry, bool) {
	switch msg.Type {
	case tea.KeyEsc:
		return Entry{}, true
	case tea.KeyEnter:
		return p.chosen()
	case tea.KeyUp:
		p.cursor = max(0, p.cursor-1)
	case tea.KeyDown:
		p.cursor = min(len(p.matches)-1, p.cursor+1)
	default:
		p.input, _ = p.input.Update(msg)
		p.filter()
	}

	return Entry{}, false
}

func (p *Model) chosen() (Entry, bool) {
	if p.cursor < 0 || p.cursor >= len(p.matches) {
		return Entry{}, false
	}

	return p.matches[p.cursor], true
}

func (p *Model) mouse(msg tea.MouseMsg) (Entry, bool) {
	row := msg.Y - p.rowsTop
	inside := msg.X >= p.x && msg.X < p.x+p.w && msg.Y >= p.y && msg.Y < p.y+p.h
	isPress := msg.Action == tea.MouseActionPress

	switch {
	case !inside:
		return Entry{}, isPress
	case row < 0 || row >= p.visibleCount():
		return Entry{}, false
	case isPress:
		p.cursor = p.firstVisible() + row

		return p.chosen()
	default:
		p.cursor = p.firstVisible() + row

		return Entry{}, false
	}
}

const checkWidth = 3
