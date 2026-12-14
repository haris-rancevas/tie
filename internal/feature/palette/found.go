package palette

import (
	"fmt"

	"tie/internal/core/search"
)

const foundLabel = "%s:%d  %s"

func (p *Model) showFound(found search.FoundMsg) {
	if query, ok := p.searchQuery(); !ok || query != found.Query {
		return
	}

	entries := make([]Entry, len(found.Matches))

	for i, match := range found.Matches {
		entries[i] = Entry{Label: fmt.Sprintf(foundLabel, match.Path, match.Line, match.Text), Path: match.Path, Line: match.Line, Col: match.Col}
	}

	p.found, p.foundFor = entries, found.Query
	p.filter()
}
