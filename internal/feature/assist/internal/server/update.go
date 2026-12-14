package server

import (
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/core/lsp"
	"tie/internal/core/lsp/project"
	"tie/internal/feature/editor"
)

type Effect struct {
	Status        string
	Symbols       *Symbols
	Missing       *project.Server
	Restarted     string
	RestartFailed string
}

func (s *Session) Update(msg tea.Msg, editors []*editor.Model) (tea.Cmd, Effect, bool) {
	switch msg := msg.(type) {
	case startedMsg:
		cmd, effect := s.started(msg, editors)

		return cmd, effect, true
	case missingMsg:
		return nil, Effect{Missing: &msg.srv}, true
	case installedMsg:
		cmd, effect := s.installed(msg)

		return cmd, effect, true
	case DiagnosticsMsg:
		return s.gotDiagnostics(msg, editors), Effect{}, true
	case spinner.TickMsg:
		return s.spin(msg), Effect{}, true
	case SymbolsMsg:
		applyScopes(editors, msg)

		return nil, Effect{Symbols: &Symbols{msg.path, msg.symbols}}, true
	}

	return nil, Effect{}, false
}

func (s *Session) started(msg startedMsg, editors []*editor.Model) (tea.Cmd, Effect) {
	if msg.err != nil {
		cmd := s.launch(msg.srv, msg.tried+1, append(msg.earlier, msg.err.Error()))

		return cmd, s.restartOutcome(msg.srv)
	}

	s.servers[msg.srv.Key()] = server{status: running, client: msg.client, name: s.servers[msg.srv.Key()].name}

	for _, e := range editors {
		if srv, ok := s.serverFor(e); ok && srv.ID == msg.srv.ID {
			s.didOpen(msg.client, srv, e)
		}
	}

	return listen(msg.client), s.restartOutcome(msg.srv)
}

func (s *Session) restartOutcome(srv project.Server) Effect {
	current := s.servers[srv.Key()]

	if !s.restarting[srv.Key()] || current.status == starting {
		return Effect{}
	}

	delete(s.restarting, srv.Key())

	if current.status == running {
		return Effect{Restarted: current.name}
	}

	return Effect{RestartFailed: current.name}
}

func (s *Session) spin(msg spinner.TickMsg) tea.Cmd {
	if !s.anyStarting() {
		return nil
	}

	var cmd tea.Cmd
	s.spinner, cmd = s.spinner.Update(msg)

	return cmd
}

func (s *Session) anyStarting() bool {
	for _, srv := range s.servers {
		if srv.status == starting || srv.status == installing {
			return true
		}
	}

	return false
}

func listen(c *lsp.Client) tea.Cmd {
	return func() tea.Msg { return DiagnosticsMsg{c, <-c.Events} }
}
