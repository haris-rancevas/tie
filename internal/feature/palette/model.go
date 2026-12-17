package palette

import (
	"github.com/charmbracelet/bubbles/textinput"

	"tie/internal/core/search"
)

type Entry struct {
	Label   string
	Hint    string
	Path    string
	Action  string
	Buffer  string
	Line    int
	Col     int
	Setting string
	Value   any
	Toggle  bool
	Checked bool
}

type Sources struct {
	Root, Folder string
	Files        []string
	Recent       []string
	Commands     []Entry
	Buffers      []string
	Symbols      []Entry
	SearchScope  string
}

const (
	recentHint   = "recent"
	hintSpacing  = "   "
	SearchPrefix = "%"
	searchHint   = "Search text in "
	searching    = "Searching"
	noMatches    = "No matches"
)

type Model struct {
	search     *search.Search
	sources    Sources
	input      textinput.Model
	matches    []Entry
	cursor     int
	x, y, w, h int
	rowsTop    int
	found      []Entry
	foundFor   string
}

func New(sources Sources, prefix string) *Model {
	input := textinput.New()
	input.Prompt = ""
	input.SetValue(prefix)
	input.CursorEnd()
	input.Focus()
	p := &Model{search: search.New(sources.Root, sources.Folder, sources.Files), sources: sources, input: input}
	p.filter()

	return p
}

func (p *Model) SetBounds(x, y, w, h int) { p.x, p.y, p.w, p.h = x, y, w, h }
