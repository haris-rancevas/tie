package testkit

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"tie/config"
	"tie/internal/app/internal/routing"
)

type FakeClip struct{ Text string }

func (f *FakeClip) ReadAll() (string, error) { return f.Text, nil }

func (f *FakeClip) WriteAll(s string) error { f.Text = s; return nil }

const TabBarY = 0

func UseTrueColor(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(termenv.Ascii) })
}

func Exists(path string) bool {
	_, err := os.Stat(path)

	return err == nil
}

func Drive(t *testing.T, m *routing.Model, cmd tea.Cmd, done func(tea.Msg) bool) {
	t.Helper()
	msgs := make(chan tea.Msg, 64)
	var run func(tea.Cmd)
	run = func(c tea.Cmd) {
		if c != nil {
			go func() { msgs <- c() }()
		}
	}

	run(cmd)
	deadline := time.After(20 * time.Second)

	for {
		select {
		case msg := <-msgs:
			if batch, ok := msg.(tea.BatchMsg); ok {
				for _, c := range batch {
					run(c)
				}

				continue
			}

			if msg == nil {
				continue
			}

			_, next := m.Update(msg)
			run(next)

			if done(msg) {
				return
			}
		case <-deadline:
			t.Fatal("timed out waiting for message")
		}
	}
}

func Deliver(m *routing.Model, cmd tea.Cmd) {
	if cmd == nil {
		return
	}

	switch msg := cmd().(type) {
	case tea.BatchMsg:
		for _, c := range msg {
			Deliver(m, c)
		}
	case nil:
	default:
		m.Update(msg)
	}
}

func Setup(t *testing.T) (*routing.Model, string, *FakeClip) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("hello foo\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "b.txt"), []byte("bbb\n"), 0o644)
	clip := &FakeClip{}
	m := routing.New(dir, clip, config.Default())
	t.Cleanup(m.Close)
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 20})

	return m, dir, clip
}

func OpenA(t *testing.T) *routing.Model {
	m, _, _ := Setup(t)
	m.Update(Key(tea.KeyEnter))

	return m
}

func OpenTwoTabs(t *testing.T) *routing.Model {
	m, _, _ := Setup(t)
	KeepFromTree(m, 0)
	KeepFromTree(m, 1)
	m.View()

	return m
}

func OpenSettingsModal(t *testing.T) *routing.Model {
	t.Helper()
	m := OpenTwoTabs(t)
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 34})
	m.Update(Key(tea.KeyCtrlO))
	m.View()

	return m
}
