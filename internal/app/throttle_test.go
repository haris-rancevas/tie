package app

import (
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

func pointerAt(x, y int) tea.MouseMsg {
	return tea.MouseMsg{X: x, Y: y, Action: tea.MouseActionMotion, Button: tea.MouseButtonNone}
}

func TestPointerMovesWithinAFrameAreHandledOnceAtTheLatestPosition(t *testing.T) {
	sent := make(chan tea.Msg, 1)
	throttle := NewPointerThrottle()
	throttle.Attach(func(msg tea.Msg) { sent <- msg })

	if got := throttle.Filter(nil, pointerAt(1, 1)); got != pointerAt(1, 1) {
		t.Fatalf("first move should pass straight through, got %v", got)
	}
	if got := throttle.Filter(nil, pointerAt(2, 1)); got != nil {
		t.Fatalf("a second move in the same frame should wait, got %v", got)
	}
	if got := throttle.Filter(nil, pointerAt(3, 1)); got != nil {
		t.Fatalf("a third move in the same frame should wait, got %v", got)
	}

	select {
	case later := <-sent:
		if got := throttle.Filter(nil, later); got != pointerAt(3, 1) {
			t.Fatalf("the frame should end at the latest position, got %v", got)
		}
	case <-time.After(time.Second):
		t.Fatal("the held move was never delivered")
	}
}

func TestClicksAndKeysAreNeverHeld(t *testing.T) {
	throttle := NewPointerThrottle()
	throttle.Attach(func(tea.Msg) {})
	throttle.Filter(nil, pointerAt(1, 1))

	click := tea.MouseMsg{X: 2, Y: 1, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft}
	if got := throttle.Filter(nil, click); got != click {
		t.Fatalf("click held, got %v", got)
	}
	keyPress := tea.KeyMsg{Type: tea.KeyEnter}
	if got, ok := throttle.Filter(nil, keyPress).(tea.KeyMsg); !ok || got.String() != keyPress.String() {
		t.Fatalf("key held, got %v", got)
	}
}
