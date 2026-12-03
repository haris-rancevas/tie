package app

import (
	"regexp"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// pointerFrame matches Bubble Tea's 60 frames a second; more moves than that are never drawn.
const pointerFrame = time.Second / 60

type pointerSettledMsg struct{}

// PointerThrottle hands at most one pointer move per frame to the model, always ending on the latest.
type PointerThrottle struct {
	send      func(tea.Msg)
	handled   time.Time
	held      *tea.MouseMsg
	scheduled bool
}

func NewPointerThrottle() *PointerThrottle { return &PointerThrottle{} }

func (t *PointerThrottle) Attach(send func(tea.Msg)) { t.send = send }

func (t *PointerThrottle) Filter(_ tea.Model, msg tea.Msg) tea.Msg {
	switch msg := msg.(type) {
	case pointerSettledMsg:
		t.scheduled = false
		return t.release()
	case tea.KeyMsg:
		if isSplitMouseReport(msg) {
			return nil
		}
	case tea.MouseMsg:
		if !isPointerMove(msg) {
			t.held = nil
			return msg
		}
		return t.move(msg)
	}
	return msg
}

// splitMouseReport is the tail of a mouse report that reached Bubble Tea in two reads,
// which it hands over as typed text.
var splitMouseReport = regexp.MustCompile(`^\[?<?[0-9]*;[0-9;]*[Mm]$`)

func isSplitMouseReport(msg tea.KeyMsg) bool {
	return msg.Type == tea.KeyRunes && !msg.Paste && splitMouseReport.MatchString(string(msg.Runes))
}

func (t *PointerThrottle) move(msg tea.MouseMsg) tea.Msg {
	wait := pointerFrame - time.Since(t.handled)
	if wait <= 0 && !t.scheduled {
		t.handled = time.Now()
		return msg
	}
	t.held = &msg
	if !t.scheduled {
		t.scheduled = true
		time.AfterFunc(max(0, wait), func() { t.send(pointerSettledMsg{}) })
	}
	return nil
}

func (t *PointerThrottle) release() tea.Msg {
	if t.held == nil {
		return nil
	}
	msg := *t.held
	t.held, t.handled = nil, time.Now()
	return msg
}
