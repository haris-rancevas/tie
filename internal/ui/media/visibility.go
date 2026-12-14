package media

import (
	tea "github.com/charmbracelet/bubbletea"
)

func (v *Viewer) SetVisible(visible bool) tea.Cmd {
	if v.hidden != visible {
		return nil
	}

	v.hidden = !visible
	v.generation++

	if !visible || !v.playing {
		return nil
	}

	return v.schedule()
}

func (v *Viewer) Update(msg tea.Msg) (tea.Cmd, bool) {
	switch msg := msg.(type) {
	case tickMsg:
		return v.advance(msg), msg.viewer == v
	case loadedMsg:
		return v.loaded(msg), msg.viewer == v
	case sentMsg:
		if msg.viewer != v {
			return nil, false
		}

		return v.allSent(msg), true
	}

	return nil, false
}

func (v *Viewer) advance(tick tickMsg) tea.Cmd {
	if tick.viewer != v || tick.generation != v.generation || !v.playing || v.hidden {
		return nil
	}

	v.current = (v.current + 1) % len(v.frames)

	return v.schedule()
}

func (v *Viewer) TogglePlay() tea.Cmd {
	if !v.animated() {
		return nil
	}

	v.playing = !v.playing
	v.generation++

	if v.playedByTerminal() {
		v.renderer.(animator).SetPlaying(v.sent[0], v.playing)
	}

	return v.schedule()
}

func (v *Viewer) Close() {
	v.closed.Store(true)
	v.forget(append(v.sent, v.id))
	v.frames, v.anim, v.drawn, v.sent, v.sequence, v.cache, v.playing = nil, nil, nil, nil, nil, rendered{frame: -1}, false
}

func (v *Viewer) forget(ids []uint32) {
	if store, ok := v.renderer.(idForgetter); ok {
		for _, id := range ids {
			store.ForgetID(id)
		}
	}
}
