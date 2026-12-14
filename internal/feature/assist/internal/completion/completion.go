package completion

import (
	"cmp"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/sahilm/fuzzy"

	"tie/internal/core/lsp"
)

const (
	maxRows      = 10
	maxLabel     = 40
	maxDetail    = 30
	columnGap    = "  "
	iconGap      = " "
	labelOverrun = "…"
)

type Outcome int

const (
	Ignored Outcome = iota
	Moved
	Accepted
	Dismissed
	ToggleDetails
)

type entry struct {
	lsp.CompletionItem
	matched []int
}

type Model struct {
	all    []lsp.CompletionItem
	shown  []entry
	cursor int
	top    int
}

func New(items []lsp.CompletionItem, prefix string) *Model {
	m := &Model{all: items}

	if !m.Filter(prefix) {
		return nil
	}

	return m
}

func (m *Model) Filter(prefix string) bool {
	var exact, starts, loose []entry

	for _, match := range fuzzy.FindFrom(prefix, labelsOf(m.all)) {
		e := entry{m.all[match.Index], match.MatchedIndexes}

		switch label := strings.ToLower(e.Label); {
		case label == strings.ToLower(prefix):
			exact = append(exact, e)
		case strings.HasPrefix(label, strings.ToLower(prefix)):
			starts = append(starts, e)
		default:
			loose = append(loose, e)
		}
	}

	slices.SortStableFunc(starts, func(x, y entry) int { return cmp.Compare(m.indexOf(x), m.indexOf(y)) })
	m.shown, m.cursor, m.top = slices.Concat(exact, starts, loose), 0, 0

	if prefix == "" {
		m.shown = make([]entry, len(m.all))

		for i, item := range m.all {
			m.shown[i] = entry{CompletionItem: item}
		}
	}

	return len(m.shown) > 0
}

type labelsOf []lsp.CompletionItem

func (l labelsOf) String(i int) string { return l[i].Label }
func (l labelsOf) Len() int            { return len(l) }

func (m *Model) indexOf(e entry) int {
	return slices.IndexFunc(m.all, func(item lsp.CompletionItem) bool { return item.Label == e.Label && item.Kind == e.Kind })
}

func (m *Model) Chosen() lsp.CompletionItem { return m.shown[m.cursor].CompletionItem }

func (m *Model) Describe(described lsp.CompletionItem) {
	same := func(item lsp.CompletionItem) bool {
		return item.Label == described.Label && item.Kind == described.Kind
	}

	for i := range m.all {
		if same(m.all[i]) {
			m.all[i] = described
		}
	}

	for i := range m.shown {
		if same(m.shown[i].CompletionItem) {
			m.shown[i].CompletionItem = described
		}
	}
}

func (m *Model) Key(msg tea.KeyMsg) Outcome {
	switch msg.String() {
	case "up":
		m.move(-1)

		return Moved
	case "down":
		m.move(1)

		return Moved
	case "tab", "enter":
		return Accepted
	case "esc":
		return Dismissed
	case "ctrl+@":
		return ToggleDetails
	}

	return Ignored
}

func (m *Model) move(step int) {
	m.cursor = (m.cursor + step + len(m.shown)) % len(m.shown)
	m.top = min(m.top, m.cursor)
	m.top = max(m.top, m.cursor-maxRows+1)
}
