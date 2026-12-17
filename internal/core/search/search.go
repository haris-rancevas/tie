package search

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf16"

	tea "github.com/charmbracelet/bubbletea"
)

const (
	maxMatches  = 500
	binaryProbe = 8000
	leadRunes   = 30
	shownLead   = 12
	cut         = "…"
)

type Match struct {
	Path      string
	Line, Col int
	Text      string
}

type FoundMsg struct {
	ctx     context.Context
	Query   string
	Matches []Match
}

func (m FoundMsg) Canceled() bool { return m.ctx != nil && m.ctx.Err() != nil }

type Search struct {
	root, folder, query string
	files               []string
	cancel              context.CancelFunc
}

func New(root, folder string, files []string) *Search {
	if folder == "" {
		folder = root
	}

	return &Search{root: root, folder: folder, files: files, cancel: func() {}}
}

func (s *Search) For(query string) tea.Cmd {
	if query == s.query {
		return nil
	}

	s.Stop()
	s.query = query

	if query == "" {
		return nil
	}

	ctx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel
	root, folder, files := s.root, s.folder, s.files

	return func() tea.Msg {
		return FoundMsg{ctx: ctx, Query: query, Matches: find(ctx, root, folder, files, query)}
	}
}

func (s *Search) Stop() { s.cancel() }

func find(ctx context.Context, root, folder string, files []string, query string) []Match {
	needle := []byte(strings.ToLower(query))
	var matches []Match

	for _, relative := range files {
		if ctx.Err() != nil || len(matches) >= maxMatches {
			break
		}

		if path := filepath.Join(root, relative); within(folder, path) {
			matches = append(matches, inFile(path, relative, needle)...)
		}
	}

	if ctx.Err() != nil {
		return nil
	}

	return matches[:min(len(matches), maxMatches)]
}

func within(folder, path string) bool {
	return strings.HasPrefix(path, folder+string(filepath.Separator))
}

func inFile(path, relative string, needle []byte) []Match {
	data, err := os.ReadFile(path)

	if err != nil || bytes.IndexByte(data[:min(len(data), binaryProbe)], 0) >= 0 || !bytes.Contains(bytes.ToLower(data), needle) {
		return nil
	}

	var matches []Match

	for i, line := range strings.Split(string(data), "\n") {
		at := strings.Index(strings.ToLower(line), string(needle))

		if at >= 0 {
			matches = append(matches, Match{relative, i + 1, utf16Length(line[:at]), around(line, at)})
		}
	}

	return matches
}

func utf16Length(text string) int { return len(utf16.Encode([]rune(text))) }

func around(line string, at int) string {
	lead := strings.TrimLeft(line[:at], " \t")
	rest := strings.TrimRight(line[at:], " \t\r")

	if runes := []rune(lead); len(runes) > leadRunes {
		lead = cut + string(runes[len(runes)-shownLead:])
	}

	return lead + rest
}
