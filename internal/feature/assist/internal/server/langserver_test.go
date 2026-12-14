package server

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"tie/config"
	"tie/internal/core/lsp"
	"tie/internal/core/lsp/project"
	"tie/internal/feature/editor"
	"tie/internal/ui/icons"
	"tie/internal/ui/theme"
)

func goEditor() *editor.Model {
	return editor.New("x.go", "package x\n", config.Default().ResolvedSettings(), nil)
}

func TestLabelShowsTheServerState(t *testing.T) {
	s, e := newSession("."), goEditor()
	cases := map[status]struct {
		text  string
		color lipgloss.TerminalColor
	}{running: {icons.UI().Running, theme.Success}, unavailable: {icons.UI().Running, theme.ErrorFg}, notStarted: {"", nil}}

	for state, want := range cases {
		s.servers[keyOf(s, e)] = server{status: state}

		if text, color := s.State(e); text != want.text || color != want.color {
			t.Errorf("status %d: %q %v, want %q %v", state, text, color, want.text, want.color)
		}
	}
}

func TestNameIsTheServerCommand(t *testing.T) {
	s, e := newSession("."), goEditor()

	if got := s.Name(e); got != "gopls" {
		t.Fatalf("name %q", got)
	}
}

func TestSpinnerAnimatesWhileTheServerStarts(t *testing.T) {
	s, e := newSession("."), goEditor()
	s.servers[keyOf(s, e)] = server{status: starting}
	first, _ := s.State(e)
	s.Update(s.spinner.Tick(), nil)

	if next, _ := s.State(e); next == first || next == "" {
		t.Fatalf("spinner should animate: %q -> %q", first, next)
	}
}

func missingServer(install ...string) project.Server {
	return project.Server{ID: "fake", Cmd: []string{"tie-test-no-such-server"}, Install: install}
}

func TestMissingServerOffersInstallOnlyWhenItKnowsHow(t *testing.T) {
	s := newSession(".")

	if cmd := s.start(missingServer()); cmd != nil {
		t.Fatal("no install command, nothing to offer")
	}

	_, effect, _ := s.Update(s.start(missingServer("true"))(), nil)

	if effect.Missing == nil || effect.Missing.ID != "fake" {
		t.Fatalf("effect %+v", effect)
	}
}

func TestInstallReportsFailureAndMissingPath(t *testing.T) {
	cases := map[string][]string{
		"installing tie-test-no-such-server failed: boom":              {"sh", "-c", "echo boom; exit 1"},
		"tie-test-no-such-server installed, but it isn't on your PATH": {"true"},
	}

	for want, install := range cases {
		s := newSession(".")
		srv := missingServer(install...)
		var installed tea.Msg

		for _, c := range s.Install(srv)().(tea.BatchMsg) {
			if msg, ok := c().(installedMsg); ok {
				installed = msg
			}
		}

		_, effect, _ := s.Update(installed, nil)

		if effect.Status != want || s.servers[srv.Key()].status != unavailable {
			t.Errorf("got %q status %d, want %q", effect.Status, s.servers[srv.Key()].status, want)
		}
	}
}

func TestMissingServerIsMarkedInTheErrorColor(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(termenv.Ascii)
	s, e := newSession("."), goEditor()
	s.servers[keyOf(s, e)] = server{status: unavailable}

	if _, color := s.State(e); color != theme.ErrorFg {
		t.Fatalf("%v should be the error color", color)
	}

	if !s.Missing(e) {
		t.Fatal("gopls has an install command, so it should count as installable-missing")
	}
}

func TestServerInstalledLaterIsPickedUp(t *testing.T) {
	s := newSession(".")
	s.cfg.Languages = config.Languages{
		Servers:    map[string][]string{"fake": {"true"}},
		Extensions: map[string]config.FileType{".zz": {Server: "fake", LanguageID: "zz"}},
	}

	e := editor.New("x.zz", "x\n", config.Default().ResolvedSettings(), nil)
	s.servers[keyOf(s, e)] = server{status: unavailable}

	if cmd := s.Opened(e); cmd == nil || s.servers[keyOf(s, e)].status != starting {
		t.Fatalf("a server that is now on PATH should start, status %d", s.servers[keyOf(s, e)].status)
	}

	s.servers[keyOf(s, e)] = server{status: unavailable}

	if cmd := s.Retry(e); cmd == nil || s.servers[keyOf(s, e)].status != starting {
		t.Fatal("Retry should start a server that has appeared since")
	}
}

func TestRetryWithoutAnEditorDoesNothing(t *testing.T) {
	if newSession(".").Retry(nil) != nil {
		t.Fatal("no editor, nothing to retry")
	}
}

func fakeServerEditor(s *Session) *editor.Model {
	s.cfg.Languages = config.Languages{
		Servers:    map[string][]string{"fake": {"true"}},
		Install:    map[string][]string{"fake": {"true"}},
		Extensions: map[string]config.FileType{".zz": {Server: "fake", LanguageID: "zz"}},
	}

	return editor.New("x.zz", "x\n", config.Default().ResolvedSettings(), nil)
}

func TestServerThatFailsToStartIsNotMistakenForMissing(t *testing.T) {
	s := newSession(".")
	e := fakeServerEditor(s)
	srv, _ := s.serverFor(e)
	_, effect, _ := s.Update(startedMsg{srv: srv, err: errors.New("could not find tsserver")}, nil)

	if s.Missing(e) {
		t.Fatal("an installed server that crashed is not missing")
	}

	if failure, failed := s.Failure(e); !failed || failure != "could not find tsserver" {
		t.Fatalf("failure %q %v", failure, failed)
	}

	if effect.Status != "" {
		t.Fatalf("the footer should not spell out the error: %q", effect.Status)
	}

	if text, _ := s.State(e); text == "" || s.Opened(e) != nil || s.Retry(e) != nil {
		t.Fatal("a failed server shows in the footer and is only restarted on request")
	}

	if s.Restart(e) == nil || s.servers[keyOf(s, e)].status != starting {
		t.Fatal("Restart should start it again")
	}
}

func serverWith(s *Session, primary, fallback []string) *editor.Model {
	s.cfg.Languages = config.Languages{
		Servers:    map[string][]string{"fake": primary},
		Fallback:   map[string][]string{"fake": fallback},
		Install:    map[string][]string{"fake": {"true"}},
		Extensions: map[string]config.FileType{".zz": {Server: "fake", LanguageID: "zz"}},
	}

	return editor.New("x.zz", "x\n", config.Default().ResolvedSettings(), nil)
}

func runUntilSettled(t *testing.T, s *Session, cmd tea.Cmd) {
	t.Helper()

	for range 4 {
		msg := findStarted(cmd)

		if msg == nil {
			return
		}

		cmd, _, _ = s.Update(msg, nil)
	}
}

func findStarted(cmd tea.Cmd) tea.Msg {
	if cmd == nil {
		return nil
	}

	switch msg := cmd().(type) {
	case startedMsg, missingMsg:
		return msg
	case tea.BatchMsg:
		for _, c := range msg {
			if found := findStarted(c); found != nil {
				return found
			}
		}
	}

	return nil
}

const crash = "echo boom >&2; exit 1"

func TestFallbackStartsWhenTheMainServerCrashes(t *testing.T) {
	s := newSession(".")
	e := serverWith(s, []string{"sh", "-c", crash}, []string{"false"})
	runUntilSettled(t, s, s.Opened(e))
	failure, failed := s.Failure(e)

	if !failed || !strings.Contains(failure, "sh:") || !strings.Contains(failure, "false:") {
		t.Fatalf("both attempts should be tried and reported, got %q (failed %v)", failure, failed)
	}
}

func TestFallbackIsUsedWhenTheMainServerIsNotInstalled(t *testing.T) {
	s := newSession(".")
	e := serverWith(s, []string{"tie-test-no-such-server"}, []string{"sh", "-c", crash})
	runUntilSettled(t, s, s.Opened(e))

	if s.Missing(e) {
		t.Fatal("with a fallback available, nothing should be offered for install")
	}

	if _, failed := s.Failure(e); !failed {
		t.Fatal("the fallback should have been started (and here, failed)")
	}
}

func TestEachProjectGetsItsOwnServer(t *testing.T) {
	open := t.TempDir()

	for _, project := range []string{"api", "web"} {
		os.MkdirAll(filepath.Join(open, project), 0o755)
		os.WriteFile(filepath.Join(open, project, "package.json"), []byte("{}"), 0o644)
	}

	s := newSession(open)
	s.cfg.Languages = config.Languages{
		Servers:    map[string][]string{"fake": {"sh", "-c", "sleep 5"}},
		Roots:      map[string][]string{"fake": {"package.json"}},
		Extensions: map[string]config.FileType{".zz": {Server: "fake", LanguageID: "zz"}},
	}

	api := editor.New(filepath.Join(open, "api", "a.zz"), "x\n", config.Default().ResolvedSettings(), nil)
	web := editor.New(filepath.Join(open, "web", "b.zz"), "x\n", config.Default().ResolvedSettings(), nil)

	if s.Opened(api) == nil || s.Opened(web) == nil {
		t.Fatal("a file in a second project should start a second server")
	}

	apiServer, _ := s.serverFor(api)

	if apiServer.Root != filepath.Join(open, "api") {
		t.Fatalf("server root %s, want the api project", apiServer.Root)
	}
}

func keyOf(s *Session, e *editor.Model) string {
	srv, _ := s.serverFor(e)

	return srv.Key()
}

func TestARunningServerCanBeRestarted(t *testing.T) {
	s := newSession(".")
	e := fakeServerEditor(s)
	client, _ := io.Pipe()
	s.servers[keyOf(s, e)] = server{status: running, client: lsp.NewClient(client, io.Discard)}
	s.synced[e] = e.Buf.Version

	if cmd := s.Restart(e); cmd == nil || s.servers[keyOf(s, e)].status != starting {
		t.Fatalf("restart should start the server again, status %d", s.servers[keyOf(s, e)].status)
	}

	if _, open := s.synced[e]; open {
		t.Fatal("the file should be opened again in the restarted server")
	}
}

func TestARestartedServerSaysSoOnceItIsBack(t *testing.T) {
	s := newSession(".")
	e := fakeServerEditor(s)
	pipe, _ := io.Pipe()
	s.servers[keyOf(s, e)] = server{status: running, name: "fake", client: lsp.NewClient(pipe, io.Discard)}
	s.Restart(e)
	srv, _ := s.serverFor(e)
	back := startedMsg{srv: srv, client: lsp.NewClient(pipe, io.Discard)}

	if _, effect, _ := s.Update(back, []*editor.Model{e}); effect.Restarted != "true" {
		t.Fatalf("restarted server named %q, want its command", effect.Restarted)
	}

	if _, effect, _ := s.Update(back, []*editor.Model{e}); effect.Restarted != "" {
		t.Fatal("only the first start after a restart counts as restarted")
	}
}

func TestARestartThatFailsSaysSo(t *testing.T) {
	s := newSession(".")
	e := fakeServerEditor(s)
	pipe, _ := io.Pipe()
	s.servers[keyOf(s, e)] = server{status: running, name: "fake", client: lsp.NewClient(pipe, io.Discard)}
	s.Restart(e)
	srv, _ := s.serverFor(e)
	crashed := startedMsg{srv: srv, err: errors.New("exit status 1")}

	if _, effect, _ := s.Update(crashed, []*editor.Model{e}); effect.RestartFailed != "true" || effect.Restarted != "" {
		t.Fatalf("a restart that cannot start should say it failed, got %+v", effect)
	}
}

func newSession(root string) *Session { return New(root, config.Default()) }
