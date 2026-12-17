package server

import (
	"github.com/charmbracelet/bubbles/spinner"

	"tie/config"
	"tie/internal/core/lsp"
	"tie/internal/core/lsp/project"
	"tie/internal/feature/editor"
)

type status int

const (
	notStarted status = iota
	starting
	running
	unavailable
	installing
	failed
)

const installingLabel = "installing"

type server struct {
	status  status
	client  *lsp.Client
	failure string
	name    string
}

type Session struct {
	cfg        *config.Config
	root       string
	servers    map[string]server
	synced     map[*editor.Model]int
	roots      map[string]string
	diags      map[string][]lsp.Diagnostic
	closed     map[string]bool
	spinner    spinner.Model
	restarting map[string]bool
}

type (
	startedMsg struct {
		srv     project.Server
		tried   int
		earlier []string
		client  *lsp.Client
		err     error
	}

	DiagnosticsMsg struct {
		client *lsp.Client
		d      lsp.Diagnostics
	}

	missingMsg   struct{ srv project.Server }
	installedMsg struct {
		srv project.Server
		out []byte
		err error
	}
)

func New(root string, cfg *config.Config) *Session {
	return &Session{cfg: cfg,
		root:       root,
		servers:    map[string]server{},
		synced:     map[*editor.Model]int{},
		roots:      map[string]string{},
		restarting: map[string]bool{},
		diags:      map[string][]lsp.Diagnostic{},
		closed:     map[string]bool{},
		spinner:    spinner.New(spinner.WithSpinner(spinner.MiniDot)),
	}
}

func (s *Session) Client(e *editor.Model) *lsp.Client {
	srv, _ := s.serverFor(e)

	return s.servers[srv.Key()].client
}
