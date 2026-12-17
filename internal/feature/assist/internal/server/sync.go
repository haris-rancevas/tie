package server

import (
	"cmp"

	"github.com/charmbracelet/lipgloss"

	"tie/internal/feature/editor"
	"tie/internal/ui/icons"
	"tie/internal/ui/theme"
)

func (s *Session) Sync(editors []*editor.Model) {
	for _, e := range editors {
		v, open := s.synced[e]

		if c := s.Client(e); c != nil && open && v != e.Buf.Version {
			c.DidChange(e.Path, e.Buf.Version+1, e.Buf.String())
			s.synced[e] = e.Buf.Version
		}
	}
}

func (s *Session) Forget(e *editor.Model) {
	if c := s.Client(e); c != nil {
		if _, open := s.synced[e]; open {
			c.DidClose(e.Path)
		}
	}

	if e.Buf.Dirty {
		delete(s.diags, e.Path)
	}

	s.closed[e.Path] = true
	delete(s.synced, e)
	delete(s.roots, e.Path)
}

func (s *Session) State(e *editor.Model) (string, lipgloss.TerminalColor) {
	if e == nil {
		return "", nil
	}

	srv, ok := s.serverFor(e)

	if !ok {
		return icons.UI().Running, theme.ErrorFg
	}

	switch s.servers[srv.Key()].status {
	case starting:
		return s.spinner.View(), nil
	case installing:
		return s.spinner.View() + " " + installingLabel, nil
	case running:
		return icons.UI().Running, theme.Success
	case unavailable, failed:
		return icons.UI().Running, theme.ErrorFg
	}

	return "", nil
}

func (s *Session) Running(e *editor.Model) bool {
	srv, ok := s.serverFor(e)

	return ok && s.servers[srv.Key()].status == running
}

func (s *Session) Name(e *editor.Model) string {
	srv, ok := s.serverFor(e)

	if !ok {
		return ""
	}

	return cmp.Or(s.servers[srv.Key()].name, srv.Cmd[0])
}

func (s *Session) Missing(e *editor.Model) bool {
	if e == nil {
		return false
	}

	srv, ok := s.serverFor(e)

	return ok && len(srv.Install) > 0 && s.servers[srv.Key()].status == unavailable
}

func (s *Session) Close() {
	for _, srv := range s.servers {
		if srv.status == running {
			srv.client.Close()
		}
	}
}
