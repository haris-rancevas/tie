package server

import (
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/core/lsp"
	"tie/internal/core/lsp/project"
	"tie/internal/feature/editor"
)

func candidates(srv project.Server) [][]string {
	if len(srv.Fallback) == 0 {
		return [][]string{srv.Cmd}
	}

	return [][]string{srv.Cmd, srv.Fallback}
}

func (s *Session) start(srv project.Server) tea.Cmd { return s.launch(srv, 0, nil) }

const typescriptServer = "typescript-language-server"

func (s *Session) launch(srv project.Server, from int, earlier []string) tea.Cmd {
	all := candidates(srv)

	for i := from; i < len(all); i++ {
		program, err := project.Resolve(srv.Root, all[i][0])

		if err != nil {
			continue
		}

		s.servers[srv.Key()] = server{status: starting, name: all[i][0]}
		root, argv, settings := srv.Root, append([]string{program}, all[i][1:]...), srv.Settings

		if all[i][0] == typescriptServer {
			home, _ := os.UserHomeDir()
			settings = project.WithTypeScript(settings, root, program, home)
		}

		return tea.Batch(s.spinner.Tick, func() tea.Msg {
			c, err := lsp.Start(root, argv, settings)

			return startedMsg{srv: srv, tried: i, earlier: earlier, client: c, err: err}
		})
	}

	if len(earlier) > 0 {
		s.servers[srv.Key()] = server{status: failed, failure: strings.Join(earlier, "\n"), name: srv.Cmd[0]}

		return nil
	}

	s.servers[srv.Key()] = server{status: unavailable}

	return offerInstall(srv)
}

func (s *Session) didOpen(c *lsp.Client, srv project.Server, e *editor.Model) {
	if _, open := s.synced[e]; open {
		return
	}

	c.DidOpen(e.Path, srv.Lang, e.Buf.String())
	s.synced[e] = e.Buf.Version
}
