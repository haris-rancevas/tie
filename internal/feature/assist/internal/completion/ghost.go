package completion

import (
	"strings"

	"tie/internal/core/snippet"
)

func (m *Model) Ghost(typed string) string {
	item := m.Chosen()
	text := item.Insert

	if item.Snippet {
		text, _, _ = snippet.Parse(text)
	}

	firstLine, _, _ := strings.Cut(text, "\n")
	rest, ok := strings.CutPrefix(firstLine, typed)

	if !ok {
		return ""
	}

	return rest
}
