package documents_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"tie/config"
	"tie/internal/app/internal/routing"
	"tie/internal/app/internal/testkit"
	"tie/internal/core/git"
	"tie/internal/ui/theme"
)

func repoWithModifiedFile(t *testing.T) (dir, path string) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}

	dir = t.TempDir()
	run := func(args ...string) {
		cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)

		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s", args, out)
		}
	}

	path = filepath.Join(dir, "a.txt")
	os.WriteFile(path, []byte("one\ntwo\n"), 0o644)
	run("init", "-q")
	run("add", ".")
	run("commit", "-qm", "init")
	os.WriteFile(path, []byte("one\nTWO\n"), 0o644)

	return dir, path
}

func TestGitStatusAndLineMarkersAppear(t *testing.T) {
	dir, path := repoWithModifiedFile(t)
	m := routing.New(dir, &testkit.FakeClip{}, config.Default())
	t.Cleanup(m.Close)
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 20})
	testkit.UseTrueColor(t)
	m.OpenOnStart(path)
	style, _ := theme.GitStatus("modified")
	modified := lipgloss.ColorProfile().FromColor(style.GetForeground()).Sequence(false)
	testkit.Drive(t, m, m.Init(), func(tea.Msg) bool {
		return strings.Contains(strings.Split(m.View(), "\n")[testkit.EditorY(1)], modified) && strings.Contains(ansi.Strip(m.View()), "M")
	})
}

func TestShowDiffOpensReadOnlyDiffTab(t *testing.T) {
	dir, path := repoWithModifiedFile(t)
	m := routing.New(dir, &testkit.FakeClip{}, config.Default())
	t.Cleanup(m.Close)
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 20})
	m.Session.Open(path)
	_, cmd := m.Update(testkit.Key(tea.KeyCtrlG))
	testkit.Drive(t, m, cmd, func(msg tea.Msg) bool { _, ok := msg.(git.DiffMsg); return ok })
	diff := m.Docs.Current()

	if filepath.Base(diff.Path) != "a.txt.diff" || !strings.Contains(diff.Buf.String(), "+TWO") {
		t.Fatalf("diff tab %s: %q", diff.Path, diff.Buf.String())
	}

	before := diff.Buf.String()
	m.Update(testkit.Key(tea.KeyRunes, 'x'))
	m.Update(testkit.Key(tea.KeyCtrlS))

	if diff.Buf.String() != before {
		t.Fatal("diff tab must be read-only")
	}

	if _, err := os.Stat(diff.Path); err == nil {
		t.Fatal("saving a diff tab must not create a file")
	}
}

func TestStatusBarShowsGitBranch(t *testing.T) {
	dir, path := repoWithModifiedFile(t)
	m := routing.New(dir, &testkit.FakeClip{}, config.Default())
	t.Cleanup(m.Close)
	m.Update(tea.WindowSizeMsg{Width: 140, Height: 20})
	m.OpenOnStart(path)
	testkit.Drive(t, m, m.Init(), func(msg tea.Msg) bool { _, ok := msg.(git.StatusMsg); return ok })

	if m.GitBranch == "" || !strings.Contains(testkit.StatusLine(m), m.GitBranch) {
		t.Fatalf("branch %q missing from %q", m.GitBranch, testkit.StatusLine(m))
	}
}
