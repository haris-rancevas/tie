package settings

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"ide/config"
)

func run(d *Dialog, cmd tea.Cmd) {
	for _, msg := range execute(cmd) {
		run(d, d.Update(msg))
	}
}

func execute(cmd tea.Cmd) []tea.Msg {
	if cmd == nil {
		return nil
	}
	result := make(chan tea.Msg, 1)
	go func() { result <- cmd() }()
	select {
	case msg := <-result:
		if batch, ok := msg.(tea.BatchMsg); ok {
			var all []tea.Msg
			for _, c := range batch {
				all = append(all, execute(c)...)
			}
			return all
		}
		return []tea.Msg{msg}
	case <-time.After(50 * time.Millisecond):
		return nil
	}
}

func press(d *Dialog, keys ...tea.KeyType) {
	for _, k := range keys {
		run(d, d.Update(tea.KeyMsg{Type: k}))
	}
}

func open() *Dialog {
	d := New(config.Default().Settings, []string{"monokai", "dracula"})
	run(d, d.Init())
	return d
}

func TestDialogShowsAllSettings(t *testing.T) {
	view := ansi.Strip(open().View())
	for _, label := range []string{"Settings", "Tab width", "Sidebar width", "Syntax theme", "Hover delay", "Show hidden files"} {
		if !strings.Contains(view, label) {
			t.Errorf("missing %q in\n%s", label, view)
		}
	}
}

func TestEscCancelsWithoutChanges(t *testing.T) {
	d := open()
	press(d, tea.KeyDown, tea.KeyEsc)
	if !d.Done() || d.Saved() {
		t.Fatal("esc should close without saving")
	}
}

func TestChangingTabWidthAndConfirming(t *testing.T) {
	d := open()
	press(d, tea.KeyRight)
	for i := 0; i < 10 && !d.Done(); i++ {
		press(d, tea.KeyEnter)
	}
	if !d.Done() || !d.Saved() {
		t.Fatal("enter through the form should save")
	}
	if got := d.Result().TabWidth; got != 8 {
		t.Fatalf("tab width %d, want 8", got)
	}
	if d.Result().SidebarWidth != config.Default().Settings.SidebarWidth {
		t.Fatal("untouched settings must keep their values")
	}
}
