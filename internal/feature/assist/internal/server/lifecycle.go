package server

import (
	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/core/lsp"
	"tie/internal/core/lsp/project"
	"tie/internal/feature/assist/internal/server/diagnostics"
	"tie/internal/feature/editor"
)

func (s *Session) Opened(e *editor.Model) tea.Cmd {
	e.SetDiagnostics(diagnostics.ForBuffer(e.Buf, s.diags[e.Path]))
	srv, ok := s.serverFor(e)

	if !ok {
		return nil
	}

	switch current := s.servers[srv.Key()]; current.status {
	case running:
		s.didOpen(current.client, srv, e)
	case notStarted:
		return s.start(srv)
	case unavailable:
		return s.Retry(e)
	}

	return nil
}

func (s *Session) Failure(e *editor.Model) (string, bool) {
	srv, ok := s.serverFor(e)
	current := s.servers[srv.Key()]

	return current.failure, ok && current.status == failed
}

func (s *Session) Restart(e *editor.Model) tea.Cmd {
	srv, ok := s.serverFor(e)
	current := s.servers[srv.Key()]

	switch {
	case !ok:
		return nil
	case current.status == failed:
		s.restarting[srv.Key()] = true

		return s.start(srv)
	case current.status == running:
		s.restarting[srv.Key()] = true
		s.unsync(srv)

		return tea.Batch(closeInBackground(current.client), s.start(srv))
	}

	return nil
}

func (s *Session) Replace(e *editor.Model, editors []*editor.Model, replace func()) tea.Cmd {
	var cmds []tea.Cmd

	if old, ok := s.serverFor(e); ok {
		for other := range s.synced {
			if srv, _ := s.serverFor(other); srv.Key() == old.Key() {
				delete(s.diags, other.Path)
			}
		}

		s.unsync(old)

		if current := s.servers[old.Key()]; current.status == running {
			cmds = append(cmds, closeInBackground(current.client))
		}

		delete(s.servers, old.Key())
	}

	replace()

	for _, other := range editors {
		cmds = append(cmds, s.Opened(other))
	}

	return tea.Batch(cmds...)
}

func (s *Session) unsync(srv project.Server) {
	for e := range s.synced {
		if other, _ := s.serverFor(e); other.Key() == srv.Key() {
			delete(s.synced, e)
		}
	}
}

func closeInBackground(c *lsp.Client) tea.Cmd {
	return func() tea.Msg {
		c.Close()

		return nil
	}
}

func (s *Session) serverFor(e *editor.Model) (project.Server, bool) {
	if e == nil {
		return project.Server{}, false
	}

	srv, ok := project.ForPath(s.cfg.Languages, e.Path)
	srv.Root = s.projectRoot(e.Path, srv.Markers)

	return srv, ok
}

func (s *Session) projectRoot(path string, markers []string) string {
	root, known := s.roots[path]

	if !known {
		root = project.ProjectRoot(path, s.root, markers)
		s.roots[path] = root
	}

	return root
}

func (s *Session) Retry(e *editor.Model) tea.Cmd {
	if e == nil {
		return nil
	}

	srv, ok := s.serverFor(e)

	if !ok || s.servers[srv.Key()].status != unavailable {
		return nil
	}

	for _, argv := range candidates(srv) {
		if _, err := project.Resolve(srv.Root, argv[0]); err == nil {
			return s.start(srv)
		}
	}

	return nil
}
