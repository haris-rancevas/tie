package documents_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"tie/config"
	"tie/internal/app/internal/routing"
	"tie/internal/app/internal/testkit"
	"tie/internal/core/git"
	"tie/internal/core/watch"
)

func TestOpenFilesFollowChangesMadeOutsideTie(t *testing.T) {
	m, dir, _ := testkit.Setup(t)
	m.Session.Open(filepath.Join(dir, "a.txt"))
	m.Session.Open(filepath.Join(dir, "b.txt"))
	clean, dirty := m.Docs.Tabs.Documents()[0], m.Docs.Tabs.Documents()[1]
	dirty.Buf.Insert("mine ")
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("changed outside\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "b.txt"), []byte("also changed\n"), 0o644)
	m.Update(watch.ChangedMsg{})

	if clean.Buf.String() != "changed outside\n" {
		t.Fatalf("clean tab should reload, has %q", clean.Buf.String())
	}

	if !strings.HasPrefix(dirty.Buf.String(), "mine ") {
		t.Fatalf("unsaved edits must win, has %q", dirty.Buf.String())
	}
}

func TestGitFolderIsWatchedSoOutsideCommitsShowUp(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, ".git", "refs", "heads"), 0o755)
	m := routing.New(dir, &testkit.FakeClip{}, config.Default())
	defer m.Close()
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 20})

	if !slices.Contains(m.Session.Watcher.Watching(), filepath.Join(dir, ".git")) {
		t.Fatalf("watching %v", m.Session.Watcher.Watching())
	}
}

func TestComingBackToTieRefreshesGit(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}

	dir := t.TempDir()
	file := filepath.Join(dir, "a.txt")
	os.WriteFile(file, []byte("one\n"), 0o644)

	for _, args := range [][]string{{"init", "-q"}, {"add", "."}, {"commit", "-qm", "init"}} {
		exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@t"}, args...)...).Run()
	}

	m := routing.New(dir, &testkit.FakeClip{}, config.Default())
	defer m.Close()
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 20})
	os.WriteFile(file, []byte("changed elsewhere\n"), 0o644)
	_, cmd := m.Update(tea.FocusMsg{})
	testkit.Drive(t, m, cmd, func(msg tea.Msg) bool { _, ok := msg.(git.StatusMsg); return ok })

	if m.GitChanged != 1 {
		t.Fatalf("changed files %d after regaining focus", m.GitChanged)
	}
}
