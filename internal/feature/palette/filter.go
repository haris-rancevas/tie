package palette

import (
	"slices"
	"strconv"
	"strings"

	"github.com/sahilm/fuzzy"
)

type mode struct {
	prefix      string
	description string
	entries     func(s Sources) []Entry
}

const lineModePrefix = ":"

var modes = []mode{
	{">", "commands", func(s Sources) []Entry { return s.Commands }},
	{"#", "open tabs", func(s Sources) []Entry { return labeled(s.Buffers, func(e *Entry, b string) { e.Buffer = b }) }},
	{"@", "symbols", func(s Sources) []Entry { return s.Symbols }},
	{"", "files", files},
}

func files(s Sources) []Entry {
	recent := labeled(s.Recent, func(e *Entry, f string) { e.Path, e.Hint = f, recentHint })
	rest := labeled(slices.DeleteFunc(slices.Clone(s.Files), func(f string) bool { return slices.Contains(s.Recent, f) }), func(e *Entry, f string) { e.Path = f })

	return append(recent, rest...)
}

func hints() string {
	parts := []string{lineModePrefix + " go to line"}

	for _, m := range modes {
		if m.prefix != "" {
			parts = append(parts, m.prefix+" "+m.description)
		}
	}

	return strings.Join(append(parts, SearchPrefix+" search"), hintSpacing)
}

func (p *Model) SetSymbols(symbols []Entry) {
	p.sources.Symbols = symbols
	p.filter()
}

func labeled(items []string, set func(*Entry, string)) []Entry {
	entries := make([]Entry, len(items))

	for i, item := range items {
		entries[i].Label = item
		set(&entries[i], item)
	}

	return entries
}

func (p *Model) filter() {
	p.cursor = 0
	text := p.input.Value()

	if line, isLine := strings.CutPrefix(text, lineModePrefix); isLine {
		p.matches = goToLine(line)

		return
	}

	if query, ok := p.searchQuery(); ok {
		p.matches = nil

		if query == p.foundFor {
			p.matches = p.found
		}

		return
	}

	for _, m := range modes {
		if query, ok := strings.CutPrefix(text, m.prefix); ok {
			p.matches = fuzzyMatch(m.entries(p.sources), strings.TrimSpace(query))

			return
		}
	}
}

func (p *Model) searchQuery() (string, bool) {
	query, ok := strings.CutPrefix(p.input.Value(), SearchPrefix)

	if !ok {
		return "", false
	}

	return strings.TrimSpace(query), true
}

func (p *Model) emptyMessage() string {
	query, ok := p.searchQuery()

	switch {
	case ok && query == "":
		return searchHint + p.sources.SearchScope
	case ok && query != p.foundFor:
		return searching
	}

	return noMatches
}

func goToLine(text string) []Entry {
	n, err := strconv.Atoi(strings.TrimSpace(text))

	if err != nil || n < 1 {
		return nil
	}

	return []Entry{{Label: "Go to line " + strconv.Itoa(n), Line: n}}
}

type labels []Entry

func (l labels) String(i int) string { return l[i].Label }
func (l labels) Len() int            { return len(l) }

func fuzzyMatch(entries []Entry, query string) []Entry {
	if query == "" {
		return entries
	}

	found := fuzzy.FindFrom(query, labels(entries))
	matches := make([]Entry, len(found))

	for i, f := range found {
		matches[i] = entries[f.Index]
	}

	return matches
}
